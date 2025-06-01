package filterRepository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	filterDomainRepository "github.com/SoySergo/backend/internal/modules/filter/domain/repository"
	"github.com/jackc/pgx/v5"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

type filtersResidentEstateRepo struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewFiltersResidentEstateRepository(db *database.PostgresDB, logger *zap.Logger) filterDomainRepository.FiltersResidentEstateRepository {
	return &filtersResidentEstateRepo{
		db:     db,
		logger: logger,
	}
}

func (r *filtersResidentEstateRepo) Create(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> Create"
	// start := time.Now()

	query := `
		INSERT INTO resident_estate_filters (
			user_id, sort, sort_order, country_ids, region_ids, province_ids, 
			city_ids, district_ids, neighborhood_ids, category_ids, 
			min_price, max_price, min_area, max_area, lang, marker_type, rooms
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
		) RETURNING id, last_used, date_create`

	var id int64
	var lastUsed, dateCreate time.Time

	err := r.db.Pool.QueryRow(ctx, query,
		filters.UserID, filters.Sort, filters.SortOrder,
		filters.CountryIDs, filters.RegionIDs, filters.ProvinceIDs,
		filters.CityIDs, filters.DistrictIDs, filters.NeighborhoodIDs,
		filters.CategoryIDs, filters.MinPrice, filters.MaxPrice,
		filters.MinArea, filters.MaxArea, filters.Lang, filters.MarkerType, filters.Rooms,
	).Scan(&id, &lastUsed, &dateCreate)

	if err != nil {
		r.logger.Error("Failed to create filter", zap.Error(err))
		return nil, errors.NewDatabaseError(err, fmt.Sprintf("failed to create filter. UserID: %v", filters.UserID))
	}

	r.logger.Debug(operation, zap.Int("UserID: ", filters.UserID))

	filters.ID = id
	filters.LastUsed = lastUsed
	filters.DateCreate = dateCreate

	return filters, nil
}

func (r *filtersResidentEstateRepo) Update(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> Update"

	query := `
		UPDATE resident_estate_filters SET
			sort = $2, sort_order = $3, country_ids = $4, region_ids = $5, 
			province_ids = $6, city_ids = $7, district_ids = $8, 
			neighborhood_ids = $9, category_ids = $10, min_price = $11, 
			max_price = $12, min_area = $13, max_area = $14, 
			lang = $15, marker_type = $16, rooms = $17
		WHERE id = $1 AND user_id = $18
		RETURNING last_used, date_create`

	var lastUsed, dateCreate time.Time

	err := r.db.Pool.QueryRow(ctx, query,
		filters.ID, filters.Sort, filters.SortOrder,
		filters.CountryIDs, filters.RegionIDs, filters.ProvinceIDs,
		filters.CityIDs, filters.DistrictIDs, filters.NeighborhoodIDs,
		filters.CategoryIDs, filters.MinPrice, filters.MaxPrice,
		filters.MinArea, filters.MaxArea, filters.Lang, filters.MarkerType, filters.Rooms,
		filters.UserID,
	).Scan(&lastUsed, &dateCreate)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("filter not found or access denied")
		}
		r.logger.Error("Failed to update filter", zap.String("operation: ", operation), zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to update filter")
	}

	filters.LastUsed = lastUsed
	filters.DateCreate = dateCreate

	return filters, nil
}

func (r *filtersResidentEstateRepo) UpdateBuilder(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> Update"

	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	addField := func(condition bool, fieldName string, value interface{}) {
		if condition {
			setParts = append(setParts, fmt.Sprintf("%s = $%d", fieldName, argIndex))
			args = append(args, value)
			argIndex++
		}
	}

	// Only add if fields are non-zero / not empty / not nil
	addField(filters.Sort != "", "sort", filters.Sort)
	addField(filters.SortOrder != "", "sort_order", filters.SortOrder)
	addField(len(filters.CountryIDs) > 0, "country_ids", filters.CountryIDs)
	addField(len(filters.RegionIDs) > 0, "region_ids", filters.RegionIDs)
	addField(len(filters.ProvinceIDs) > 0, "province_ids", filters.ProvinceIDs)
	addField(len(filters.CityIDs) > 0, "city_ids", filters.CityIDs)
	addField(len(filters.DistrictIDs) > 0, "district_ids", filters.DistrictIDs)
	addField(len(filters.NeighborhoodIDs) > 0, "neighborhood_ids", filters.NeighborhoodIDs)
	addField(len(filters.CategoryIDs) > 0, "category_ids", filters.CategoryIDs)
	addField(filters.MinPrice != nil, "min_price", filters.MinPrice)
	addField(filters.MaxPrice != nil, "max_price", filters.MaxPrice)
	addField(filters.MinArea != nil, "min_rooms", filters.MinArea)
	addField(filters.MaxArea != nil, "max_rooms", filters.MaxArea)
	addField(filters.Lang != "", "lang", filters.Lang)
	addField(filters.MarkerType != "", "marker_type", filters.MarkerType)
	addField(len(filters.Rooms) > 0, "rooms", filters.Rooms)

	// Add WHERE clause
	args = append(args, filters.ID, filters.UserID)
	query := fmt.Sprintf(`
		UPDATE resident_estate_filters SET
			%s
		WHERE id = $%d AND user_id = $%d
		RETURNING last_used, date_create`,
		strings.Join(setParts, ", "),
		argIndex, argIndex+1,
	)

	var lastUsed, dateCreate time.Time
	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&lastUsed, &dateCreate)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("filter not found or access denied")
		}
		r.logger.Error("Failed to update filter", zap.String("operation: ", operation), zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to update filter")
	}

	filters.LastUsed = lastUsed
	filters.DateCreate = dateCreate
	return filters, nil
}

func (r *filtersResidentEstateRepo) Delete(ctx context.Context, filterID int64, userID int) error {
	operation := "Filter -> Repository -> FilterResidentEstate -> Delete"

	query := `DELETE FROM resident_estate_filters WHERE id = $1 AND user_id = $2`

	result, err := r.db.Pool.Exec(ctx, query, filterID, userID)
	if err != nil {
		r.logger.Error("Failed to delete filter",
			zap.String("operation: ", operation),
			zap.Error(err))
		return errors.NewDatabaseError(err, "Failed to delete filter")
	}

	if result.RowsAffected() == 0 {
		return errors.NewEmptyResultError("filter not found or access denied").WithDetails(
			map[string]any{
				"filterID": filterID,
			})
	}

	return nil
}

func (r *filtersResidentEstateRepo) GetListByUserID(ctx context.Context, userID int) ([]filterDomain.ResidentEstateFiltersFool, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetListByUserID"

	query := `
	SELECT ref.id, ref.user_id, ref.sort, ref.sort_order, ref.country_ids, ref.region_ids, 
		ref.province_ids, ref.city_ids, ref.district_ids, ref.neighborhood_ids, 
		ref.category_ids, ref.min_price, ref.max_price, ref.min_area, ref.max_area, 
		ref.lang, ref.marker_type, ref.last_used, ref.date_create, ref.rooms,
		ST_AsGeoJSON(fg.geometry)
	FROM resident_estate_filters AS ref
	LEFT JOIN filter_geometry_resident_estate AS fg ON ref.id = fg.filter_id
	WHERE ref.user_id = $1 
	ORDER BY ref.last_used DESC, ref.id`

	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		r.logger.Error(
			operation,
			zap.String("Message: ", "failed get list by user id"),
			zap.Int("UserID: ", userID),
			zap.Error(err))
		return nil, errors.NewDatabaseError(
			err,
			fmt.Sprintf("failed to get filters list. UserID: %v", userID))
	}
	defer rows.Close()

	filtersMap := make(map[int64]*filterDomain.ResidentEstateFiltersFool)
	var filterIDsInOrder []int64

	for rows.Next() {
		var (
			filterID int64
			filter   filterDomain.ResidentEstateFilter

			geometryJSON []byte
		)

		err := rows.Scan(
			&filter.ID, &filter.UserID, &filter.Sort, &filter.SortOrder,
			&filter.CountryIDs, &filter.RegionIDs, &filter.ProvinceIDs,
			&filter.CityIDs, &filter.DistrictIDs, &filter.NeighborhoodIDs,
			&filter.CategoryIDs, &filter.MinPrice, &filter.MaxPrice,
			&filter.MinArea, &filter.MaxArea, &filter.Lang, &filter.MarkerType,
			&filter.LastUsed, &filter.DateCreate, &filter.Rooms,
			&geometryJSON,
		)
		if err != nil {
			r.logger.Error("Failed to scan filter", zap.Error(err))
			continue
		}

		filterID = filter.ID

		// Добавляем новый фильтр в map, если ещё не добавлен
		if _, exists := filtersMap[filterID]; !exists {
			filtersMap[filterID] = &filterDomain.ResidentEstateFiltersFool{
				ResidentEstateFilter: filter,
				Geometry:             []filterDomain.FilterGeometry{},
			}
			filterIDsInOrder = append(filterIDsInOrder, filterID)
		}

		// Добавляем геометрию, если она есть
		if len(geometryJSON) > 0 {
			r.logger.Debug("GetList", zap.Any("RawGeometry", geometryJSON))
			geometry, err := geojson.UnmarshalGeometry(geometryJSON)
			if err != nil {
				r.logger.Warn("Failed to unmarshal geometry", zap.Error(err))
			} else {
				filtersMap[filterID].Geometry = append(filtersMap[filterID].Geometry, filterDomain.FilterGeometry{
					Geometry: *geometry,
				})
			}
		}
	}

	// Сохраняем порядок фильтров
	var filters []filterDomain.ResidentEstateFiltersFool

	if len(filterIDsInOrder) > 0 {
		for _, id := range filterIDsInOrder {
			if f, ok := filtersMap[id]; ok {
				filters = append(filters, *f)
			}
		}
		return filters, nil
	}

	return nil, errors.NewEmptyResultError("filters not found")
}

func (r *filtersResidentEstateRepo) GetByID(ctx context.Context, userID int, filterID int64) (*filterDomain.ResidentEstateFiltersFool, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetByID"

	query := `
		SELECT ref.id, ref.user_id, ref.sort, ref.sort_order, ref.country_ids, ref.region_ids, 
			ref.province_ids, ref.city_ids, ref.district_ids, ref.neighborhood_ids, 
			ref.category_ids, ref.min_price, ref.max_price, ref.min_area, ref.max_area,
			ref.lang, ref.marker_type, ref.last_used, ref.date_create, ref.rooms,
			ST_AsGeoJSON(fg.geometry)
		FROM resident_estate_filters ref
		LEFT JOIN filter_geometry_resident_estate fg ON ref.id = fg.filter_id
		WHERE ref.id = $1 AND ref.user_id = $2 
		ORDER BY fg.last_used DESC`

	rows, err := r.db.Pool.Query(ctx, query, filterID, userID)
	if err != nil {
		r.logger.Error(operation, zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to get filter").WithDetails(
			map[string]any{
				"filterID": filterID,
			})
	}
	defer rows.Close()

	var filter *filterDomain.ResidentEstateFiltersFool

	for rows.Next() {
		var (
			geometryJSON []byte
			tempFilter   filterDomain.ResidentEstateFilter
		)

		err := rows.Scan(
			&tempFilter.ID, &tempFilter.UserID, &tempFilter.Sort, &tempFilter.SortOrder,
			&tempFilter.CountryIDs, &tempFilter.RegionIDs, &tempFilter.ProvinceIDs,
			&tempFilter.CityIDs, &tempFilter.DistrictIDs, &tempFilter.NeighborhoodIDs,
			&tempFilter.CategoryIDs, &tempFilter.MinPrice, &tempFilter.MaxPrice,
			&tempFilter.MinArea, &tempFilter.MaxArea, &tempFilter.Lang, &tempFilter.MarkerType,
			&tempFilter.LastUsed, &tempFilter.DateCreate, &tempFilter.Rooms,
			&geometryJSON,
		)
		if err != nil {
			r.logger.Error("Failed to scan filter", zap.Error(err))
			continue
		}

		// Инициализировать структуру один раз
		if filter == nil {
			filter = &filterDomain.ResidentEstateFiltersFool{
				ResidentEstateFilter: tempFilter,
				Geometry:             []filterDomain.FilterGeometry{},
			}
		}

		if len(geometryJSON) > 0 {
			geometry, err := geojson.UnmarshalGeometry(geometryJSON)
			if err != nil {
				r.logger.Warn("Failed to unmarshal geometry", zap.Error(err))
			} else {
				filter.Geometry = append(filter.Geometry, filterDomain.FilterGeometry{
					Geometry: *geometry,
				})
			}
		}
	}

	if filter == nil {
		return nil, errors.NewEmptyResultError("filter not found").WithDetails(
			map[string]any{
				"filterID": filterID,
			})
	}

	return filter, nil
}

func (r *filtersResidentEstateRepo) GetLastUsed(ctx context.Context, userID int) (*filterDomain.ResidentEstateFiltersFool, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetLastUsed"

	query := `
		SELECT ref.id, ref.user_id, ref.sort, ref.sort_order, ref.country_ids, ref.region_ids, 
			ref.province_ids, ref.city_ids, ref.district_ids, ref.neighborhood_ids, 
			ref.category_ids, ref.min_price, ref.max_price, ref.min_area, ref.max_area,
			ref.lang, ref.marker_type, ref.last_used, ref.date_create, ref.rooms,
			ST_AsGeoJSON(fg.geometry)
		FROM resident_estate_filters ref
		LEFT JOIN filter_geometry_resident_estate fg ON ref.id = fg.filter_id
		WHERE ref.user_id = $1 
		ORDER BY ref.last_used DESC 
		LIMIT 10`

	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		r.logger.Error(operation, zap.Error(err))
		return nil, errors.NewDatabaseError(err, fmt.Sprintf("failed to get last used. UserID: %v", userID))
	}
	defer rows.Close()

	var filter *filterDomain.ResidentEstateFiltersFool

	for rows.Next() {
		var (
			geometryJSON []byte
			tempFilter   filterDomain.ResidentEstateFilter
		)

		err := rows.Scan(
			&tempFilter.ID, &tempFilter.UserID, &tempFilter.Sort, &tempFilter.SortOrder,
			&tempFilter.CountryIDs, &tempFilter.RegionIDs, &tempFilter.ProvinceIDs,
			&tempFilter.CityIDs, &tempFilter.DistrictIDs, &tempFilter.NeighborhoodIDs,
			&tempFilter.CategoryIDs, &tempFilter.MinPrice, &tempFilter.MaxPrice,
			&tempFilter.MinArea, &tempFilter.MaxArea, &tempFilter.Lang, &tempFilter.MarkerType,
			&tempFilter.LastUsed, &tempFilter.DateCreate, &tempFilter.Rooms,
			&geometryJSON,
		)
		if err != nil {
			r.logger.Error("Failed to scan filter", zap.Error(err))
			continue
		}

		if filter == nil {
			filter = &filterDomain.ResidentEstateFiltersFool{
				ResidentEstateFilter: tempFilter,
				Geometry:             []filterDomain.FilterGeometry{},
			}
		}

		if len(geometryJSON) > 0 {
			geometry, err := geojson.UnmarshalGeometry(geometryJSON)
			if err != nil {
				r.logger.Warn("Failed to unmarshal geometry", zap.Error(err))
			} else {
				filter.Geometry = append(filter.Geometry, filterDomain.FilterGeometry{
					Geometry: *geometry,
				})
			}
		}
	}

	if filter == nil {
		return nil, errors.NewEmptyResultError(fmt.Sprintf("filter not found. UserID: %v", userID))
	}

	return filter, nil
}

func (r *filtersResidentEstateRepo) LastUse(ctx context.Context, userID int, filterID int64) error {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetListByUserID"
	query := `
		UPDATE resident_estate_filters 
		SET last_used = CURRENT_TIMESTAMP 
		WHERE id = $1 AND user_id = $2`

	result, err := r.db.Pool.Exec(ctx, query, filterID, userID)
	if err != nil {
		r.logger.Error(
			operation,
			zap.String("Message: ", "failed to update last used filter"),
			zap.Int("UserID: ", userID),
			zap.Int64("FilterID: ", filterID),
			zap.Error(err))
		return errors.NewDatabaseError(
			err,
			fmt.Sprintf("failed to update last used filter. UserID: %v, FilterID: %v", userID, filterID))
	}

	if result.RowsAffected() == 0 {
		return errors.NewEmptyResultError(
			fmt.Sprintf("filter not found or access denied. UserID: %v", userID))
	}

	return nil
}
