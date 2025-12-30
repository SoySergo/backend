package residentEstateRepoDB

import (
	"fmt"
	"math"
	"strings"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	"go.uber.org/zap"
)

// QueryBuilder помогает строить динамические SQL запросы
type QueryBuilder struct {
	logger     *zap.Logger
	conditions []string
	args       []interface{}
	argCount   int
	page       int
	limit      int
}

// NewQueryBuilder создает новый QueryBuilder
func NewQueryBuilder(logger *zap.Logger) *QueryBuilder {
	return &QueryBuilder{
		logger:     logger,
		conditions: make([]string, 0),
		args:       make([]interface{}, 0),
		argCount:   0,
	}
}

func (qb *QueryBuilder) GetLimitOffsetClause() string {
	offset := (qb.page - 1) * qb.limit
	return fmt.Sprintf("LIMIT %d OFFSET %d", qb.limit, offset)
}

// AddCondition добавляет условие с параметрами
func (qb *QueryBuilder) AddCondition(condition string, args ...interface{}) {
	qb.conditions = append(qb.conditions, condition)
	qb.args = append(qb.args, args...)
	qb.argCount += len(args)
}

// AddInCondition добавляет IN условие для массива значений
func (qb *QueryBuilder) AddInCondition(column string, values []int) {
	if len(values) == 0 {
		return
	}

	placeholders := make([]string, len(values))
	for i, val := range values {
		qb.argCount++
		placeholders[i] = fmt.Sprintf("$%d", qb.argCount)
		qb.args = append(qb.args, val)
	}

	condition := fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", "))
	qb.conditions = append(qb.conditions, condition)
}

func AddInConditionGeneric[T any](qb *QueryBuilder, column string, values []T) {
	if len(values) == 0 {
		return
	}

	placeholders := make([]string, len(values))
	for i, val := range values {
		qb.argCount++
		placeholders[i] = fmt.Sprintf("$%d", qb.argCount)
		qb.args = append(qb.args, val)
	}

	condition := fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", "))
	qb.conditions = append(qb.conditions, condition)
}

func AddNotInConditionGeneric[T any](qb *QueryBuilder, column string, values []T) {
	if len(values) == 0 {
		return
	}

	placeholders := make([]string, len(values))
	for i, val := range values {
		qb.argCount++
		placeholders[i] = fmt.Sprintf("$%d", qb.argCount)
		qb.args = append(qb.args, val)
	}

	condition := fmt.Sprintf("%s NOT IN (%s)", column, strings.Join(placeholders, ", "))
	qb.conditions = append(qb.conditions, condition)
}

// AddInAndCondition добавляет IN условие и дополнительное AND условие (например, фильтр по user_id)
func (qb *QueryBuilder) AddInAndCondition(column string, values []uint64, andColumn string, andValue int) {
	if len(values) == 0 || andValue == 0 {
		return
	}

	placeholders := make([]string, len(values))
	for i, val := range values {
		qb.argCount++
		placeholders[i] = fmt.Sprintf("$%d", qb.argCount)
		qb.args = append(qb.args, val)
	}

	// добавляем andValue
	qb.argCount++
	andPlaceholder := fmt.Sprintf("$%d", qb.argCount)
	qb.args = append(qb.args, andValue)

	condition := fmt.Sprintf("%s IN (%s) AND %s = %s", column, strings.Join(placeholders, ", "), andColumn, andPlaceholder)
	qb.conditions = append(qb.conditions, condition)
}

// AddNotInAndCondition добавляет NOT IN условие и дополнительное AND условие
func (qb *QueryBuilder) AddNotInAndCondition(column string, values []uint64, andColumn string, andValue int) {
	if len(values) == 0 || andValue == 0 {
		return
	}

	placeholders := make([]string, len(values))
	for i, val := range values {
		qb.argCount++
		placeholders[i] = fmt.Sprintf("$%d", qb.argCount)
		qb.args = append(qb.args, val)
	}

	// добавляем andValue
	qb.argCount++
	andPlaceholder := fmt.Sprintf("$%d", qb.argCount)
	qb.args = append(qb.args, andValue)

	condition := fmt.Sprintf("%s NOT IN (%s) AND %s = %s", column, strings.Join(placeholders, ", "), andColumn, andPlaceholder)
	qb.conditions = append(qb.conditions, condition)
}

// AddGeometryCondition добавляет условие для геометрии
func (qb *QueryBuilder) AddGeometryCondition(geometry filterDomain.FilterGeometry) {
	qb.argCount++
	condition := fmt.Sprintf("ST_Within(location, ST_GeomFromGeoJSON($%d))", qb.argCount)
	qb.conditions = append(qb.conditions, condition)

	jsonGeom, err := geometry.Geometry.MarshalJSON()
	if err != nil {
		qb.logger.Error("Failed build marshal geometry", zap.Error(err))
	}
	qb.args = append(qb.args, string(jsonGeom))
}

// AddTileBoundsCondition добавляет условие для получения данных в границах тайла
func (qb *QueryBuilder) AddTileBoundsCondition(z, x, y int) {
	// Вычисляем границы тайла в Web Mercator (EPSG:3857)
	// Формула для преобразования тайловых координат в границы
	qb.argCount++
	condition := fmt.Sprintf(`
		ST_Intersects(
			location,
			ST_Transform(
				ST_TileEnvelope($%d, $%d, $%d),
				4326
			)
		)
	`, qb.argCount, qb.argCount+1, qb.argCount+2)

	qb.conditions = append(qb.conditions, condition)
	qb.args = append(qb.args, z, x, y)
	qb.argCount += 2 // добавляем еще 2, так как использовали 3 параметра, но увеличили только на 1 выше
}

// AddTileBoundsConditionManual добавляет условие для получения данных в границах тайла с ручным расчетом
func (qb *QueryBuilder) AddTileBoundsConditionManual(z, x, y int) {
	// Ручной расчет границ тайла
	n := 1 << z
	nF := float64(n)

	// Долгота
	lonMin := float64(x)/nF*360.0 - 180.0
	lonMax := float64(x+1)/nF*360.0 - 180.0

	// Широта (более сложный расчет для Mercator проекции)
	latRadMin := math.Atan(math.Sinh(math.Pi * (1 - 2*float64(y+1)/nF)))
	latRadMax := math.Atan(math.Sinh(math.Pi * (1 - 2*float64(y)/nF)))

	latMin := latRadMin * 180.0 / math.Pi
	latMax := latRadMax * 180.0 / math.Pi

	qb.argCount += 4

	condition := fmt.Sprintf(`
		ST_Intersects(
			location,
			ST_MakeEnvelope($%d, $%d, $%d, $%d, 4326)
		)
	`, qb.argCount-3, qb.argCount-2, qb.argCount-1, qb.argCount)

	qb.conditions = append(qb.conditions, condition)
	qb.args = append(qb.args, lonMin, latMin, lonMax, latMax)
}

// метод для MVT тайлов
func (qb *QueryBuilder) AddTileBoundsConditionMVT(z, x, y int) {
	// Вычисляем границы тайла в Web Mercator (EPSG:3857)
	qb.argCount++
	condition := fmt.Sprintf(`
		ST_Intersects(
			re.location,
			ST_Transform(
				ST_TileEnvelope($%d, $%d, $%d),
				4326
			)
		)
	`, qb.argCount, qb.argCount+1, qb.argCount+2)

	qb.conditions = append(qb.conditions, condition)
	qb.args = append(qb.args, z, x, y)
	qb.argCount += 2 // добавляем еще 2, так как использовали 3 параметра, но увеличили только на 1 выше
}

// GetWhereClause возвращает WHERE часть запроса для CTE
func (qb *QueryBuilder) GetWhereClause() string {
	if len(qb.conditions) == 0 {
		return ""
	}
	return "WHERE " + strings.Join(qb.conditions, " AND ")
}

// GetWhereClause возвращает AND-часть условий для подстановки в SQL
func (qb *QueryBuilder) GetAndClause() string {
	if len(qb.conditions) == 0 {
		return ""
	}
	return " AND " + strings.Join(qb.conditions, " AND ")
}

// GetArgs возвращает аргументы для запроса
func (qb *QueryBuilder) GetArgs() []interface{} {
	return qb.args
}

// buildFilters строит условия фильтрации для CTE
func buildFilters(
	logger *zap.Logger,
	filters filterDomain.ResidentEstateFiltersFool,
	markers []*markerDomain.Marker) *QueryBuilder {
	qb := NewQueryBuilder(logger)

	// Локация фильтры
	if len(filters.CountryIDs) > 0 {
		qb.AddInCondition("country_id", filters.CountryIDs)
	}

	if len(filters.RegionIDs) > 0 {
		qb.AddInCondition("region_id", filters.RegionIDs)
	}

	if len(filters.ProvinceIDs) > 0 {
		qb.AddInCondition("province_id", filters.ProvinceIDs)
	}

	if len(filters.CityIDs) > 0 {
		qb.AddInCondition("city_id", filters.CityIDs)
	}

	if len(filters.DistrictIDs) > 0 {
		qb.AddInCondition("district_id", filters.DistrictIDs)
	}

	if len(filters.NeighborhoodIDs) > 0 {
		qb.AddInCondition("neighborhood_id", filters.NeighborhoodIDs)
	}

	// Категории
	if len(filters.CategoryIDs) > 0 {
		qb.AddInCondition("category_id", filters.CategoryIDs)
	}

	// Ценовой диапазон
	if filters.MinPrice != nil {
		qb.AddCondition(fmt.Sprintf("price >= $%d", qb.argCount+1), *filters.MinPrice)
	}

	if filters.MaxPrice != nil {
		qb.AddCondition(fmt.Sprintf("price <= $%d", qb.argCount+1), *filters.MaxPrice)
	}

	// Комнаты
	if len(filters.Rooms) > 0 {
		qb.AddInCondition("rooms", filters.Rooms)
	}

	// Площадь
	if filters.MinArea != nil {
		qb.AddCondition(fmt.Sprintf("area >= $%d", qb.argCount+1), *filters.MinArea)
	}

	if filters.MaxArea != nil {
		qb.AddCondition(fmt.Sprintf("area <= $%d", qb.argCount+1), *filters.MaxArea)
	}

	// Геометрия
	for _, geometry := range filters.Geometry {
		qb.AddGeometryCondition(geometry)
	}

	// Маркеры
	if len(markers) > 0 {
		markersIds := make([]uint64, 0, len(markers))

		for _, ptr := range markers {
			if ptr != nil {
				marker := *ptr
				markersIds = append(markersIds, marker.ResidentEstateID)
			}
		}
		if filters.MarkerType == "no_view" {
			qb.logger.Debug("no view in builder")
			AddNotInConditionGeneric(qb, "id", markersIds)
		} else {
			qb.logger.Debug("standart in builder")
			AddInConditionGeneric(qb, "id", markersIds)
		}
	}

	return qb
}

// buildOrderBy строит ORDER BY часть запроса
func buildOrderBy(sort, sortOrder string) string {
	if sort == "" {
		return "ORDER BY date_create DESC"
	}

	// Валидация sort полей
	validSortFields := map[string]string{
		"price":       "price",
		"area":        "area",
		"date_create": "date_create",
		"date_update": "date_update",
		"rooms":       "rooms",
	}

	sortField, exists := validSortFields[sort]
	if !exists {
		sortField = "date_create"
	}

	order := "DESC"
	if sortOrder == "asc" || sortOrder == "ASC" {
		order = "ASC"
	}

	return fmt.Sprintf("ORDER BY %s %s", sortField, order)
}

// buildCTEQuery возвращает CTE часть запроса для предварительной фильтрации
func buildCTEQuery() string {
	return `
		WITH filtered_estates AS (
			SELECT *
			FROM resident_estate
			%s
			%s
			%s
		)`
}

// buildMainQuery возвращает основной SQL запрос с JOIN'ами
func buildMainQuery(lang string, tableName string) string {

	return fmt.Sprintf(`
		SELECT 
			re.id,
			eo.id as owner_id,
			eo.name as owner_name,
			eo.is_owner,
			eo.company_name,
			re.category_id as category_id,
			c.name as category_original,
			tc.language as category_language,
			tc.name as category_name,
			tht.house_type_id as house_type_id,
			tht.language as house_type_language,
			tht.name as house_type_name,
			tht.description as house_type_description,
			re.province_id,
			tap.language AS province_language,
			tap.name AS province_translate_name,
			re.city_id,
			ac.name AS city_name,
			tac.language AS city_language,
			tac.name AS city_translate_name,
			re.district_id,
			ad.name AS district_name,
			re.neighborhood_id,
			an.name AS neighborhood_name,
			re.street,
			re.house,
			re.is_house_visible,
			re.transport,
			ST_AsGeoJSON(re.location) as coordinates,
			re.title->>'%s' as title_name,
			re.price,
			re.area,
			re.rooms,
			re.floor,
			re.floors,
			re.preview_media,
			re.date_create,
			re.date_update
		FROM %s re
		LEFT JOIN estate_owner eo ON re.owner_id = eo.id
		LEFT JOIN administrative ac ON re.city_id = ac.id
		LEFT JOIN administrative ad ON re.district_id = ad.id
		LEFT JOIN administrative an ON re.neighborhood_id = an.id
		LEFT JOIN translate_administrative tap ON re.province_id = tap.administrative_id 
			AND tap.language = '%s'
		LEFT JOIN translate_administrative tac ON re.city_id = tac.administrative_id 
			AND tac.language = '%s'
		LEFT JOIN estate_category c ON re.category_id = c.id
		LEFT JOIN translate_categories tc ON re.category_id = tc.category_id AND tc.language = '%s'
		LEFT JOIN translate_house_type tht ON re.house_type_id = tht.house_type_id AND tht.language = '%s'
	`, lang, tableName, lang, lang, lang, lang)
}

// setPagination
func (qb *QueryBuilder) setPagination(page, limit int) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 30
	}
	qb.page = page
	qb.limit = limit
}
