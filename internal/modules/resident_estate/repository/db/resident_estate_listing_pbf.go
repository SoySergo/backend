package residentEstateRepoDB

import (
	"context"
	"fmt"
	"strings"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	locationDomainUtils "github.com/SoySergo/backend/internal/modules/location/domain/utils"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	"go.uber.org/zap"
)

// Основной метод для получения объектов в формате PBF
func (r *ResidentEstateRepo) GetResidentEstatesPBF(
	ctx context.Context,
	tileBounds locationDomainUtils.TileBounds,
	filters filterDomain.ResidentEstateFiltersFool,
	markers []*markerDomain.Marker,
) ([]byte, error) {

	r.logger.Info("Building PBF query for resident estates",
		zap.Any("tileBounds", tileBounds),
		zap.Any("filters", filters))

	qb := NewBaseQueryBuilder(r.logger)

	// Начинаем строить запрос
	r.buildTileBoundsQuery(qb, tileBounds)
	r.buildGeometryFiltersQuery(qb, filters.Geometry)
	r.buildMainQuery(qb, filters, markers)

	query, args := qb.Build()

	r.logger.Debug("Executing PBF query", zap.String("final_query", query))

	var mvtData []byte
	// var count int64
	// var countAny any

	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&mvtData)
	if err != nil {
		r.logger.Error("Failed to execute PBF query", zap.Error(err))
		return nil, fmt.Errorf("failed to execute PBF query: %w", err)
	}

	// if countAny != nil {
	// 	count = countAny.(int64)
	// }

	r.logger.Info("Successfully retrieved PBF data",

		zap.Int("mvt_size_bytes", len(mvtData)))

	return mvtData, nil
}

func (r *ResidentEstateRepo) buildTileBoundsQuery(qb *BaseQueryBuilder, bounds locationDomainUtils.TileBounds) {
	qb.AddPart("WITH tile_bounds AS (")
	qb.AddPart("SELECT ST_SetSRID(ST_MakePolygon(ST_MakeLine(ARRAY[")

	minXArg := qb.AddArg(bounds.MinX)
	maxYArg := qb.AddArg(bounds.MaxY)
	maxXArg := qb.AddArg(bounds.MaxX)
	minYArg := qb.AddArg(bounds.MinY)

	qb.AddPart(fmt.Sprintf("ST_MakePoint($%d, $%d),", minXArg, maxYArg)) // Левый верхний
	qb.AddPart(fmt.Sprintf("ST_MakePoint($%d, $%d),", maxXArg, maxYArg)) // Правый верхний
	qb.AddPart(fmt.Sprintf("ST_MakePoint($%d, $%d),", maxXArg, minYArg)) // Правый нижний
	qb.AddPart(fmt.Sprintf("ST_MakePoint($%d, $%d),", minXArg, minYArg)) // Левый нижний
	qb.AddPart(fmt.Sprintf("ST_MakePoint($%d, $%d)", minXArg, maxYArg))  // Замыкание
	qb.AddPart("])), 4326) AS geom")
	qb.AddPart("),")
}

func (r *ResidentEstateRepo) buildGeometryFiltersQuery(qb *BaseQueryBuilder, geometries []filterDomain.FilterGeometry) {
	for i, geom := range geometries {
		geoJSONStr, err := geom.Geometry.MarshalJSON()
		if err != nil {
			qb.logger.Error("Failed build marshal geometry", zap.Error(err))
		}
		geomArg := qb.AddArg(geoJSONStr)

		qb.AddPart(fmt.Sprintf("input_area_%d AS (", i+1))
		qb.AddPart("SELECT ST_SetSRID(")
		qb.AddPart(fmt.Sprintf("ST_GeomFromGeoJSON($%d),", geomArg))
		qb.AddPart("4326) AS geom")
		qb.AddPart("),")
	}
}

func (r *ResidentEstateRepo) buildMainQuery(qb *BaseQueryBuilder, filters filterDomain.ResidentEstateFiltersFool, markers []*markerDomain.Marker) {
	// JOIN для переводов
	lang := "es" // значение по умолчанию
	if filters.Lang != "" {
		lang = filters.Lang
	}

	// Начинаем основную часть запроса
	qb.AddPart("filtered_estates AS (")

	// Возврат
	qb.AddPart(fmt.Sprintf(`
	SELECT 
		r.id AS id,
		r.title->>'%s' AS title,
		r.slug AS slug,
		COALESCE(r.transport->>'name', 'Unknown') AS transport,
		r.price AS price,
		r.area AS area,
		r.rooms AS rooms,
		r.preview_media AS preview_media,
		r.category_id AS category_id,
		r.owner_id AS owner_id,
		r.location
	`, lang))

	qb.AddPart("FROM resident_estate r")
	qb.AddPart("JOIN tile_bounds tb ON ST_Intersects(r.location, tb.geom)")

	// Добавляем JOIN для пользовательских геометрий
	for i := range filters.Geometry {
		qb.AddPart(fmt.Sprintf("JOIN input_area_%d ON ST_Intersects(r.location, input_area_%d.geom)", i+1, i+1))
	}

	// Добавляем WHERE условия
	r.buildWhereConditions(qb, filters, markers)

	qb.AddPart("),")

	// Добавляем финальную часть запроса
	r.buildFinalQuery(qb, filters)
}

func (r *ResidentEstateRepo) buildWhereConditions(qb *BaseQueryBuilder, filters filterDomain.ResidentEstateFiltersFool, markers []*markerDomain.Marker) {
	whereConditions := make([]string, 0)

	// Фильтр по категориям
	if len(filters.CategoryIDs) > 0 {
		categoryArg := qb.AddArg(filters.CategoryIDs)
		whereConditions = append(whereConditions, fmt.Sprintf("r.category_id = ANY($%d)", categoryArg))
	}

	// Фильтр по количеству комнат
	if len(filters.Rooms) > 0 {
		roomsArg := qb.AddArg(filters.Rooms)
		whereConditions = append(whereConditions, fmt.Sprintf("r.rooms = ANY($%d)", roomsArg))
	}

	// Фильтр по цене
	if filters.MinPrice != nil {
		minPriceArg := qb.AddArg(*filters.MinPrice)
		whereConditions = append(whereConditions, fmt.Sprintf("r.price >= $%d", minPriceArg))
	}
	if filters.MaxPrice != nil {
		maxPriceArg := qb.AddArg(*filters.MaxPrice)
		whereConditions = append(whereConditions, fmt.Sprintf("r.price <= $%d", maxPriceArg))
	}

	// Фильтр по площади
	if filters.MinArea != nil {
		minAreaArg := qb.AddArg(*filters.MinArea)
		whereConditions = append(whereConditions, fmt.Sprintf("r.area >= $%d", minAreaArg))
	}
	if filters.MaxArea != nil {
		maxAreaArg := qb.AddArg(*filters.MaxArea)
		whereConditions = append(whereConditions, fmt.Sprintf("r.area <= $%d", maxAreaArg))
	}

	// Фильтр по географическим регионам
	r.addLocationFilters(qb, filters, &whereConditions)

	// Фильтр по маркерам
	r.addMarkerFilters(qb, markers, &whereConditions)

	// Добавляем WHERE если есть условия
	if len(whereConditions) > 0 {
		qb.AddPart("WHERE")
		qb.AddPart(strings.Join(whereConditions, " AND "))
	}
}

func (r *ResidentEstateRepo) addLocationFilters(qb *BaseQueryBuilder, filters filterDomain.ResidentEstateFiltersFool, whereConditions *[]string) {
	if len(filters.CountryIDs) > 0 {
		countryArg := qb.AddArg(filters.CountryIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.country_id = ANY($%d)", countryArg))
	}
	if len(filters.RegionIDs) > 0 {
		regionArg := qb.AddArg(filters.RegionIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.region_id = ANY($%d)", regionArg))
	}
	if len(filters.ProvinceIDs) > 0 {
		provinceArg := qb.AddArg(filters.ProvinceIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.province_id = ANY($%d)", provinceArg))
	}
	if len(filters.CityIDs) > 0 {
		cityArg := qb.AddArg(filters.CityIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.city_id = ANY($%d)", cityArg))
	}
	if len(filters.DistrictIDs) > 0 {
		districtArg := qb.AddArg(filters.DistrictIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.district_id = ANY($%d)", districtArg))
	}
	if len(filters.NeighborhoodIDs) > 0 {
		neighborhoodArg := qb.AddArg(filters.NeighborhoodIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.neighborhood_id = ANY($%d)", neighborhoodArg))
	}
}

func (r *ResidentEstateRepo) addMarkerFilters(qb *BaseQueryBuilder, markers []*markerDomain.Marker, whereConditions *[]string) {
	if len(markers) == 0 {
		return
	}

	// Разделяем маркеры на включение и исключение
	var includeIDs, excludeIDs []uint64

	for _, marker := range markers {
		if marker.Type == markerDomain.MarkerTypeNoView {
			excludeIDs = append(excludeIDs, marker.ResidentEstateID)
		} else {
			includeIDs = append(includeIDs, marker.ResidentEstateID)
		}
	}

	// Если есть ID для включения, используем только их (IN)
	if len(includeIDs) > 0 {
		includeArg := qb.AddArg(includeIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.id = ANY($%d)", includeArg))
	} else if len(excludeIDs) > 0 {
		// Если есть только ID для исключения, используем NOT IN
		excludeArg := qb.AddArg(excludeIDs)
		*whereConditions = append(*whereConditions, fmt.Sprintf("r.id NOT IN (SELECT unnest($%d::bigint[]))", excludeArg))
	}
}

func (r *ResidentEstateRepo) buildFinalQuery(qb *BaseQueryBuilder, filters filterDomain.ResidentEstateFiltersFool) {
	// Подготавливаем сортировку
	sortField := "r.id"
	sortOrder := "ASC"

	if filters.Sort != "" {
		sortField = "r." + filters.Sort
	}
	if filters.SortOrder != "" {
		sortOrder = strings.ToUpper(filters.SortOrder)
	}

	qb.AddPart("with_count AS (")
	qb.AddPart("SELECT id, slug, title, price, area, rooms, category_id, owner_id, transport,")
	qb.AddPart("COUNT(*) OVER () AS total_count,")
	qb.AddPart("ST_AsMVTGeom(r.location, tb.geom, 4096, 256, true) AS geom")
	qb.AddPart("FROM filtered_estates r")
	qb.AddPart("JOIN tile_bounds tb ON TRUE")
	qb.AddPart(fmt.Sprintf("ORDER BY %s %s", sortField, sortOrder))
	qb.AddPart(")")

	// Финальный SELECT
	qb.AddPart("SELECT ST_AsMVT(with_count, 'real_estate', 4096, 'geom') AS mvt")
	// qb.AddPart("MAX(total_count) AS total_count")
	qb.AddPart("FROM with_count;")
}
