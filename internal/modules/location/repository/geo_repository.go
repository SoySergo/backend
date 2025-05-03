package repository

import (
	"context"
	"fmt"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	"github.com/paulmach/orb"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type ReversLocationRaw struct {
	CountryID        *int
	CountryName      *string
	RegionID         *int
	RegionName       *string
	ProvinceID       *int
	ProvinceName     *string
	CityID           *int
	CityName         *string
	DistrictID       *int
	DistrictName     *string
	NeighborhoodID   *int
	NeighborhoodName *string
}

type GeoRepo struct {
	db     *database.PostgresDB
	redis  *redis.Client
	logger *zap.Logger
}

type GeoRepository interface {
	Reverse(ctx context.Context, coordinates orb.Point) (*ReversLocationRaw, error)
}

func NewGeoRepository(
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger,
) GeoRepository {
	return &GeoRepo{db: db, redis: redis, logger: logger}
}

// Вытаскиваю по координатам все границы и джоню административные единицы
func (r *GeoRepo) Reverse(ctx context.Context, coordinates orb.Point) (*ReversLocationRaw, error) {
	operation := "Location.georepository.Reverse"
	query := `
		WITH point_geom AS (
			SELECT ST_SetSRID(ST_MakePoint($1, $2), 4326) AS geom
		)
		SELECT
			c.id AS country_id, c.name AS country_name,
			rg.id AS region_id, rg.name AS region_name,
			pr.id AS province_id, pr.name AS province_name,
			ct.id AS city_id, ct.name AS city_name,
			d.id AS district_id, d.name AS district_name,
			nb.id AS neighborhood_id, nb.name AS neighborhood_name
		FROM point_geom pg
		LEFT JOIN administrative_boundaries_geometry abg ON ST_Contains(abg.geometry, pg.geom)
		LEFT JOIN country c ON c.boundaries_id = abg.id
		LEFT JOIN region rg ON rg.boundaries_id = abg.id
		LEFT JOIN province pr ON pr.boundaries_id = abg.id
		LEFT JOIN city ct ON ct.boundaries_id = abg.id
		LEFT JOIN district d ON d.boundaries_id = abg.id
		LEFT JOIN neighborhood nb ON nb.boundaries_id = abg.id
	`
	lon := coordinates.Lon()
	lat := coordinates.Lat()
	r.logger.Info("Executing spatial query",
		zap.Float64("lon", lon),
		zap.Float64("lat", lat),
	)

	rows, err := r.db.Pool.Query(ctx, query, lon, lat)
	if err != nil {
		r.logger.Error("DB query failed",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "error executing reverse geocode query with coordinates")
	}
	defer rows.Close()

	// Initialize a new ReversLocationRaw to store combined results
	var combinedInfo ReversLocationRaw
	rowCount := 0

	// Process all rows and combine the results
	for rows.Next() {
		rowCount++
		var rowInfo ReversLocationRaw
		err = rows.Scan(
			&rowInfo.CountryID, &rowInfo.CountryName,
			&rowInfo.RegionID, &rowInfo.RegionName,
			&rowInfo.ProvinceID, &rowInfo.ProvinceName,
			&rowInfo.CityID, &rowInfo.CityName,
			&rowInfo.DistrictID, &rowInfo.DistrictName,
			&rowInfo.NeighborhoodID, &rowInfo.NeighborhoodName,
		)
		if err != nil {
			r.logger.Error("Failed to scan result",
				zap.Error(err),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(
				err,
				"failed to scan reverse geocode result")
		}

		// Combine valid data from this row into our combined result
		if rowInfo.CountryID != nil && combinedInfo.CountryID == nil {
			combinedInfo.CountryID = rowInfo.CountryID
			combinedInfo.CountryName = rowInfo.CountryName
		}
		if rowInfo.RegionID != nil && combinedInfo.RegionID == nil {
			combinedInfo.RegionID = rowInfo.RegionID
			combinedInfo.RegionName = rowInfo.RegionName
		}
		if rowInfo.ProvinceID != nil && combinedInfo.ProvinceID == nil {
			combinedInfo.ProvinceID = rowInfo.ProvinceID
			combinedInfo.ProvinceName = rowInfo.ProvinceName
		}
		if rowInfo.CityID != nil && combinedInfo.CityID == nil {
			combinedInfo.CityID = rowInfo.CityID
			combinedInfo.CityName = rowInfo.CityName
		}
		if rowInfo.DistrictID != nil && combinedInfo.DistrictID == nil {
			combinedInfo.DistrictID = rowInfo.DistrictID
			combinedInfo.DistrictName = rowInfo.DistrictName
		}
		if rowInfo.NeighborhoodID != nil && combinedInfo.NeighborhoodID == nil {
			combinedInfo.NeighborhoodID = rowInfo.NeighborhoodID
			combinedInfo.NeighborhoodName = rowInfo.NeighborhoodName
		}
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Error iterating over result rows",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "error iterating over reverse geocode results")
	}

	if rowCount == 0 {
		r.logger.Warn("No location found for coordinates",
			zap.Float64("lon", lon),
			zap.Float64("lat", lat),
		)
		return nil, errors.NewNotFoundError(
			errors.ErrEmptyResult,
			fmt.Sprintf("no administrative area found for point: %v", coordinates),
		)
	}

	// Check if we have at least one non-nil field in our combined result
	hasData := combinedInfo.CountryID != nil || combinedInfo.RegionID != nil ||
		combinedInfo.ProvinceID != nil || combinedInfo.CityID != nil ||
		combinedInfo.DistrictID != nil || combinedInfo.NeighborhoodID != nil

	if !hasData {
		r.logger.Warn("No valid administrative data found in results",
			zap.Float64("lon", lon),
			zap.Float64("lat", lat),
		)
		return nil, errors.NewNotFoundError(
			errors.ErrEmptyResult,
			fmt.Sprintf("no valid administrative data found for point: %v", coordinates),
		)
	}

	r.logger.Debug("Successfully combined reverse geocode results",
		zap.Int("rows_processed", rowCount),
		zap.Float64("lon", lon),
		zap.Float64("lat", lat),
	)

	return &combinedInfo, nil
}
