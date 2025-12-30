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

type filterGeometryRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewFilterGeometryRepository(db *database.PostgresDB, logger *zap.Logger) filterDomainRepository.FilterGeometryRepository {
	return &filterGeometryRepository{
		db:     db,
		logger: logger,
	}
}

func (r *filterGeometryRepository) CreateGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error) {
	query := `
		INSERT INTO filter_geometry_resident_estate (geometry, filter_id) 
		VALUES (ST_GeomFromGeoJSON($1), $2) 
		RETURNING id, last_used`

	geojsonBytes, err := geometry.Geometry.MarshalJSON()
	if err != nil {
		return nil, errors.NewInternalError(err, "failed to marshal geometry to GeoJSON")
	}

	var id int64
	var lastUsed time.Time

	err = r.db.Pool.QueryRow(ctx, query, geojsonBytes, geometry.FilterID).Scan(&id, &lastUsed)
	if err != nil {
		r.logger.Error("Failed to create geometry", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to create geometry")
	}

	geometry.ID = id
	geometry.LastUsed = &lastUsed

	return geometry, nil
}

func (r *filterGeometryRepository) CreateRawGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error) {

	query := `
		INSERT INTO raw_filter_geometry (geometry) 
		VALUES (ST_GeomFromGeoJSON($1)) 
		RETURNING id, last_used
	`

	geojsonBytes, err := geometry.Geometry.MarshalJSON()
	if err != nil {
		return nil, errors.NewInternalError(err, "failed to marshal geometry to GeoJSON")
	}

	var id int64
	var lastUsed time.Time
	err = r.db.Pool.QueryRow(ctx, query, geojsonBytes).Scan(&id, &lastUsed)
	if err != nil {
		r.logger.Error("Failed to create geometry", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to create geometry")
	}

	geometry.ID = id
	geometry.LastUsed = &lastUsed

	return geometry, nil
}

func (r *filterGeometryRepository) UpdateGeometry(ctx context.Context, geometry *filterDomain.UpdateFilterGeometry) (*filterDomain.FilterGeometry, error) {
	var (
		queryBuilder strings.Builder
		args         []interface{}
		setClauses   []string
		paramIndex   = 1
	)

	queryBuilder.WriteString("UPDATE filter_geometry_resident_estate SET ")

	if geometry.Geometry != nil {
		geojsonBytes, err := geometry.Geometry.MarshalJSON()
		if err != nil {
			return nil, fmt.Errorf("failed to marshal geometry to GeoJSON: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("geometry = ST_GeomFromGeoJSON($%d)", paramIndex))
		args = append(args, geojsonBytes)
		paramIndex++
	}

	if geometry.FilterID != nil {
		setClauses = append(setClauses, fmt.Sprintf("filter_id = $%d", paramIndex))
		args = append(args, geometry.FilterID)
		paramIndex++
	}

	if geometry.LastUsed != nil {
		setClauses = append(setClauses, fmt.Sprintf("last_used = $%d", paramIndex))
		args = append(args, geometry.LastUsed)
		paramIndex++
	}

	if len(setClauses) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	queryBuilder.WriteString(strings.Join(setClauses, ", "))
	queryBuilder.WriteString(fmt.Sprintf(" WHERE id = $%d RETURNING id, ST_AsGeoJSON(geometry), filter_id, last_used", paramIndex))
	args = append(args, geometry.ID)

	query := queryBuilder.String()

	var (
		geoBytes []byte
		filterID int64
		lastUsed time.Time
	)

	row := r.db.Pool.QueryRow(ctx, query, args...)
	err := row.Scan(&geometry.ID, &geoBytes, &filterID, &lastUsed)
	if err != nil {
		r.logger.Error("Failed to scan updated geometry", zap.Error(err))
		return nil, fmt.Errorf("failed to scan updated geometry: %w", err)
	}

	var resGeometry filterDomain.FilterGeometry
	// Парсим GeoJSON обратно
	if len(geoBytes) > 0 {
		var geo geojson.Geometry
		if err := geo.UnmarshalJSON(geoBytes); err != nil {
			return nil, fmt.Errorf("failed to unmarshal geometry: %w", err)
		}
		resGeometry.Geometry = geo
	}

	resGeometry.FilterID = filterID
	resGeometry.ID = *geometry.ID
	resGeometry.LastUsed = &lastUsed

	return &resGeometry, nil
}

func (r *filterGeometryRepository) GetGeometriesByFilterID(ctx context.Context, filterID int) ([]filterDomain.FilterGeometry, error) {
	query := `
		SELECT id, ST_AsGeoJSON(geometry), filter_id, last_used 
		FROM filter_geometry_resident_estate 
		WHERE filter_id = $1`

	rows, err := r.db.Pool.Query(ctx, query, filterID)
	if err != nil {
		r.logger.Error("Failed to get geometries", zap.Error(err))
		return nil, fmt.Errorf("failed to get geometries: %w", err)
	}
	defer rows.Close()

	var geometries []filterDomain.FilterGeometry
	for rows.Next() {
		var geometry filterDomain.FilterGeometry
		var geojsonStr string

		err := rows.Scan(&geometry.ID, &geojsonStr, &geometry.FilterID, &geometry.LastUsed)
		if err != nil {
			r.logger.Error("Failed to scan geometry", zap.Error(err))
			continue
		}

		geom, err := geojson.UnmarshalGeometry([]byte(geojsonStr))
		if err != nil {
			r.logger.Error("Failed to unmarshal geometry", zap.Error(err))
			continue
		}

		geometry.Geometry = *geom
		geometries = append(geometries, geometry)
	}

	return geometries, nil
}

func (r *filterGeometryRepository) GetByID(ctx context.Context, id int64, raw bool) (*filterDomain.FilterGeometry, error) {
	var tName string
	if raw {
		tName = "raw_filter_geometry"
	} else {
		tName = "filter_geometry_resident_estate"
	}

	query := fmt.Sprintf(`
		SELECT id, ST_AsGeoJSON(geometry), last_used 
		FROM %s
		WHERE id = $1`, tName)

	var geometry filterDomain.FilterGeometry
	var geomStr string
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&geometry.ID, &geomStr, &geometry.LastUsed,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("geometry not found")
		}
		r.logger.Error("Failed to get geometries", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to get geometries")
	}

	geom, err := geojson.UnmarshalGeometry([]byte(geomStr))
	if err != nil {
		r.logger.Error("Failed to unmarshal geometry", zap.Error(err))
		return nil, errors.NewInternalError(err, "failed to unmarshal geometry to GeoJSON")
	}

	geometry.Geometry = *geom

	return &geometry, nil
}

func (r *filterGeometryRepository) GetByIDs(ctx context.Context, ids []int64, raw bool) ([]filterDomain.FilterGeometry, error) {
	var tName string
	if raw {
		tName = "raw_filter_geometry"
	} else {
		tName = "filter_geometry_resident_estate"
	}

	r.logger.Debug("Start getting geometries", zap.String("tableName", tName))

	if len(ids) == 0 {
		r.logger.Warn("GetByIDs called with empty ids")
		return nil, nil
	}
	query := fmt.Sprintf(`
		SELECT id, ST_AsGeoJSON(geometry), last_used 
		FROM %s
		WHERE id = ANY($1)`, tName)

	rows, err := r.db.Pool.Query(ctx, query, ids)
	if err != nil {
		if err == pgx.ErrNoRows {
			r.logger.Debug("GetByIDs", zap.String("geometry", "not found"))
			return nil, errors.NewEmptyResultError("geometry not found")
		}
		r.logger.Error("Failed to get geometries", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to get geometries")
	}

	var geometries []filterDomain.FilterGeometry
	for rows.Next() {
		var geometry filterDomain.FilterGeometry
		var geomStr string

		if err := rows.Scan(&geometry.ID, &geomStr, &geometry.LastUsed); err != nil {
			r.logger.Warn("row scan failed", zap.Error(err))
			continue
		}
		geom, err := geojson.UnmarshalGeometry([]byte(geomStr))
		if err != nil {
			r.logger.Error("Failed to unmarshal geometry", zap.Error(err))
			return nil, errors.NewInternalError(err, "failed to unmarshal geometry to GeoJSON")
		}

		r.logger.Debug("GetByIDs", zap.Any("geometry", geom))

		geometry.Geometry = *geom
		geometries = append(geometries, geometry)

	}

	return geometries, nil
}

func (r *filterGeometryRepository) DeleteGeometry(ctx context.Context, geometryID uint64) error {
	query := `DELETE FROM filter_geometry_resident_estate WHERE id = $1`

	result, err := r.db.Pool.Exec(ctx, query, geometryID)
	if err != nil {
		r.logger.Error("Failed to delete geometry", zap.Error(err))
		return fmt.Errorf("failed to delete geometry: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("geometry not found")
	}

	return nil
}

func (r *filterGeometryRepository) LastUse(ctx context.Context, geometryID uint64) error {
	operation := "Filter -> Repository -> FilterGeometry -> LastUse"

	query := `UPDATE filter_geometry_resident_estate SET last_used = CURRENT_TIMESTAMP WHERE id = $1`

	result, err := r.db.Pool.Exec(ctx, query, geometryID)
	if err != nil {
		r.logger.Error(
			operation,
			zap.String("Message: ", "failed to update last used filter"),
			zap.Uint64("GeometryID: ", geometryID),
			zap.Error(err))
		return errors.NewDatabaseError(
			err,
			fmt.Sprintf("failed to update last used geometry. GeometryID: %v", geometryID))
	}

	if result.RowsAffected() == 0 {
		return errors.NewEmptyResultError(
			fmt.Sprintf("filter not found or access denied. GeometryID: %v", geometryID))
	}

	return nil
}

// CreateBatchGeometry creates multiple geometries in a single batch
func (r *filterGeometryRepository) CreateBatchGeometry(ctx context.Context, geometries []filterDomain.FilterGeometry) ([]filterDomain.FilterGeometry, error) {
	if len(geometries) == 0 {
		return []filterDomain.FilterGeometry{}, nil
	}

	batch := &pgx.Batch{}
	query := `INSERT INTO filter_geometry_resident_estate (geometry, filter_id) VALUES (ST_GeomFromGeoJSON($1), $2) RETURNING id, last_used`

	// Prepare all queries in batch
	for _, geometry := range geometries {
		geojsonBytes, err := geometry.Geometry.MarshalJSON()
		if err != nil {
			return nil, errors.NewBadRequestError(err, "failed to marshal geometry to GeoJSON")
		}

		r.logger.Debug("CreateBatchGeometry", zap.String("Query", query))
		r.logger.Debug("CreateBatchGeometry", zap.Any("geojsonBytes", geojsonBytes))

		batch.Queue(query, geojsonBytes, geometry.FilterID)
	}

	// Execute batch
	batchResults := r.db.Pool.SendBatch(ctx, batch)
	defer batchResults.Close()

	var result []filterDomain.FilterGeometry

	// Process results
	for i, geometry := range geometries {
		var id int64
		var lastUsed time.Time

		err := batchResults.QueryRow().Scan(&id, &lastUsed)
		if err != nil {
			r.logger.Error("Failed to create geometry in batch", zap.Error(err), zap.Int("index", i))
			return nil, errors.NewDatabaseError(err, "failed to create geometry in batch")
		}

		geometry.ID = id
		geometry.LastUsed = &lastUsed
		result = append(result, geometry)
	}

	r.logger.Info("Batch geometry creation completed", zap.Int("count", len(result)))
	return result, nil
}

// UpdateBatchGeometry updates multiple geometries in a single batch
func (r *filterGeometryRepository) UpdateBatchGeometry(ctx context.Context, geometries []filterDomain.UpdateFilterGeometry) ([]filterDomain.FilterGeometry, error) {
	if len(geometries) == 0 {
		return []filterDomain.FilterGeometry{}, nil
	}

	batch := &pgx.Batch{}
	var validGeometries []filterDomain.UpdateFilterGeometry

	// Prepare all queries in batch
	for _, geometry := range geometries {
		if geometry.FilterID == nil {
			return nil, errors.NewBadRequestError(nil, "FilterID is required")
		}

		var (
			queryBuilder strings.Builder
			args         []interface{}
			setClauses   []string
			paramIndex   = 1
		)

		queryBuilder.WriteString("UPDATE filter_geometry_resident_estate SET ")

		if geometry.Geometry != nil {
			geojsonBytes, err := geometry.Geometry.MarshalJSON()
			if err != nil {
				return nil, errors.NewBadRequestError(err, "failed to marshal geometry to GeoJSON")
			}
			setClauses = append(setClauses, fmt.Sprintf("geometry = ST_GeomFromGeoJSON($%d)", paramIndex))
			args = append(args, geojsonBytes)
			paramIndex++
		}

		if geometry.LastUsed != nil {
			setClauses = append(setClauses, fmt.Sprintf("last_used = $%d", paramIndex))
			args = append(args, geometry.LastUsed)
			paramIndex++
		}

		if len(setClauses) == 0 {
			continue // Skip this geometry if no fields to update
		}

		queryBuilder.WriteString(strings.Join(setClauses, ", "))
		queryBuilder.WriteString(fmt.Sprintf(" WHERE id = $%d AND filter_id = $%d RETURNING id, ST_AsGeoJSON(geometry), filter_id, last_used", paramIndex, paramIndex+1))
		args = append(args, *geometry.ID)
		args = append(args, *geometry.FilterID)

		query := queryBuilder.String()
		r.logger.Debug("UpdateBatchGeometry", zap.String("Query", query), zap.Any("Args", args))

		batch.Queue(query, args...)
		validGeometries = append(validGeometries, geometry)
	}

	if len(validGeometries) == 0 {
		return []filterDomain.FilterGeometry{}, nil
	}

	// Execute batch
	batchResults := r.db.Pool.SendBatch(ctx, batch)
	defer batchResults.Close()

	var result []filterDomain.FilterGeometry

	// Process results
	for i := range validGeometries {
		var (
			id       int64
			geoBytes []byte
			filterID int64
			lastUsed time.Time
		)

		row := batchResults.QueryRow()
		err := row.Scan(&id, &geoBytes, &filterID, &lastUsed)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errors.NewNotFoundError(err, "geometry not found during update").WithDetails(
					map[string]any{
						"geometryID": geometries[i].ID,
					})
			}
			r.logger.Error("Failed to scan updated geometry in batch", zap.Error(err), zap.Int("index", i))
			return nil, errors.NewDatabaseError(err, "failed to scan updated geometry in batch")
		}

		var resGeometry filterDomain.FilterGeometry

		// Parse GeoJSON back
		if len(geoBytes) > 0 {
			var geo geojson.Geometry
			if err := geo.UnmarshalJSON(geoBytes); err != nil {
				return nil, errors.NewInternalError(err, "failed to unmarshal geometry")
			}
			resGeometry.Geometry = geo
		}

		resGeometry.ID = id
		resGeometry.FilterID = filterID
		resGeometry.LastUsed = &lastUsed
		result = append(result, resGeometry)
	}

	r.logger.Debug("Batch geometry update completed", zap.Int("count", len(result)))
	return result, nil
}

func (r *filterGeometryRepository) DeleteNoUsedRawGeometry(ctx context.Context) (int64, error) {
	query := `
		DELETE FROM raw_filter_geometry
		WHERE last_used < NOW() - INTERVAL '30 days'
	`

	cmdTag, err := r.db.Pool.Exec(ctx, query)
	if err != nil {
		return 0, err
	}

	return cmdTag.RowsAffected(), nil
}
