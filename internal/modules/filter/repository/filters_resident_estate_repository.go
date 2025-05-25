package filterRepository

import (
	"context"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type filtersResidentEstateRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewFiltersResidentEstateRepository(db *database.PostgresDB, logger *zap.Logger) *filtersResidentEstateRepository {
	return &filtersResidentEstateRepository{
		db:     db,
		logger: logger,
	}
}

func (r *filtersResidentEstateRepository) Create(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> Create"
	// start := time.Now()

	query := `
		INSERT INTO resident_estate_filters (
			user_id, sort, sort_order, country_ids, region_ids, province_ids, 
			city_ids, district_ids, neighborhood_ids, category_ids, 
			min_price, max_price, min_rooms, max_rooms, lang, marker_type
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		) RETURNING id, last_used, date_create`

	var id int64
	var lastUsed, dateCreate time.Time

	err := r.db.Pool.QueryRow(ctx, query,
		filters.UserID, filters.Sort, filters.SortOrder,
		filters.CountryIDs, filters.RegionIDs, filters.ProvinceIDs,
		filters.CityIDs, filters.DistrictIDs, filters.NeighborhoodIDs,
		filters.CategoryIDs, filters.MinPrice, filters.MaxPrice,
		filters.MinRooms, filters.MaxRooms, filters.Lang, filters.MarkerType,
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

func (r *filtersResidentEstateRepository) Update(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> Update"

	query := `
		UPDATE resident_estate_filters SET
			sort = $2, sort_order = $3, country_ids = $4, region_ids = $5, 
			province_ids = $6, city_ids = $7, district_ids = $8, 
			neighborhood_ids = $9, category_ids = $10, min_price = $11, 
			max_price = $12, min_rooms = $13, max_rooms = $14, 
			lang = $15, marker_type = $16
		WHERE id = $1 AND user_id = $17
		RETURNING last_used, date_create`

	var lastUsed, dateCreate time.Time

	err := r.db.Pool.QueryRow(ctx, query,
		filters.ID, filters.Sort, filters.SortOrder,
		filters.CountryIDs, filters.RegionIDs, filters.ProvinceIDs,
		filters.CityIDs, filters.DistrictIDs, filters.NeighborhoodIDs,
		filters.CategoryIDs, filters.MinPrice, filters.MaxPrice,
		filters.MinRooms, filters.MaxRooms, filters.Lang, filters.MarkerType,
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

func (r *filtersResidentEstateRepository) Delete(ctx context.Context, filterID int, userID int) error {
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
		return fmt.Errorf("filter not found or access denied")
	}

	return nil
}

func (r *filtersResidentEstateRepository) GetListByUserID(ctx context.Context, userID int) ([]filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetListByUserID"

	query := `
		SELECT id, user_id, sort, sort_order, country_ids, region_ids, 
			province_ids, city_ids, district_ids, neighborhood_ids, 
			category_ids, min_price, max_price, min_rooms, max_rooms, 
			lang, marker_type, last_used, date_create
		FROM resident_estate_filters 
		WHERE user_id = $1 
		ORDER BY last_used DESC`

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

	var filters []filterDomain.ResidentEstateFilter
	for rows.Next() {
		var filter filterDomain.ResidentEstateFilter
		err := rows.Scan(
			&filter.ID, &filter.UserID, &filter.Sort, &filter.SortOrder,
			&filter.CountryIDs, &filter.RegionIDs, &filter.ProvinceIDs,
			&filter.CityIDs, &filter.DistrictIDs, &filter.NeighborhoodIDs,
			&filter.CategoryIDs, &filter.MinPrice, &filter.MaxPrice,
			&filter.MinRooms, &filter.MaxRooms, &filter.Lang, &filter.MarkerType,
			&filter.LastUsed, &filter.DateCreate,
		)
		if err != nil {
			r.logger.Error("Failed to scan filter", zap.Error(err))
			continue
		}
		filters = append(filters, filter)
	}

	return filters, nil
}

func (r *filtersResidentEstateRepository) GetByID(ctx context.Context, userID, filterID int) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetByID"

	query := `
		SELECT id, user_id, sort, sort_order, country_ids, region_ids, 
			province_ids, city_ids, district_ids, neighborhood_ids, 
			category_ids, min_price, max_price, min_rooms, max_rooms, 
			lang, marker_type, last_used, date_create
		FROM resident_estate_filters 
		WHERE id = $1 AND user_id = $2`

	var filter filterDomain.ResidentEstateFilter
	err := r.db.Pool.QueryRow(ctx, query, filterID, userID).Scan(
		&filter.ID, &filter.UserID, &filter.Sort, &filter.SortOrder,
		&filter.CountryIDs, &filter.RegionIDs, &filter.ProvinceIDs,
		&filter.CityIDs, &filter.DistrictIDs, &filter.NeighborhoodIDs,
		&filter.CategoryIDs, &filter.MinPrice, &filter.MaxPrice,
		&filter.MinRooms, &filter.MaxRooms, &filter.Lang, &filter.MarkerType,
		&filter.LastUsed, &filter.DateCreate,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError(
				fmt.Sprintf("filter not found. UserID: %v, FilterID: %v", userID, filterID))
		}
		r.logger.Error(
			operation,
			zap.String("Message: ", "failed get list by user id"),
			zap.Int("UserID: ", userID),
			zap.Error(err))
		return nil, errors.NewDatabaseError(
			err,
			fmt.Sprintf("failed to get by id list. UserID: %v, FilterID: %v", userID, filterID))
	}

	return &filter, nil
}

func (r *filtersResidentEstateRepository) GetLastUsed(ctx context.Context, userID int) (*filterDomain.ResidentEstateFilter, error) {
	operation := "Filter -> Repository -> FilterResidentEstate -> GetLastUsed"

	query := `
		SELECT id, user_id, sort, sort_order, country_ids, region_ids, 
			province_ids, city_ids, district_ids, neighborhood_ids, 
			category_ids, min_price, max_price, min_rooms, max_rooms, 
			lang, marker_type, last_used, date_create
		FROM resident_estate_filters 
		WHERE user_id = $1 
		ORDER BY last_used DESC 
		LIMIT 1`

	var filter filterDomain.ResidentEstateFilter
	err := r.db.Pool.QueryRow(ctx, query, userID).Scan(
		&filter.ID, &filter.UserID, &filter.Sort, &filter.SortOrder,
		&filter.CountryIDs, &filter.RegionIDs, &filter.ProvinceIDs,
		&filter.CityIDs, &filter.DistrictIDs, &filter.NeighborhoodIDs,
		&filter.CategoryIDs, &filter.MinPrice, &filter.MaxPrice,
		&filter.MinRooms, &filter.MaxRooms, &filter.Lang, &filter.MarkerType,
		&filter.LastUsed, &filter.DateCreate,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError(
				fmt.Sprintf("filter not found. UserID: %v", userID))
		}

		r.logger.Error(
			operation,
			zap.String("Message: ", "failed get last used"),
			zap.Int("UserID: ", userID),
			zap.Error(err))

		return nil, errors.NewDatabaseError(
			err,
			fmt.Sprintf("failed to get last used. UserID: %v", userID))
	}

	return &filter, nil
}

func (r *filtersResidentEstateRepository) LastUse(ctx context.Context, userID, filterID int) error {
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
			zap.Int("FilterID: ", filterID),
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
