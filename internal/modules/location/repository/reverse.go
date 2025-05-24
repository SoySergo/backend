package location

import (
	"context"
	"fmt"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	domain "github.com/SoySergo/backend/internal/modules/location/domain"
	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

func (r *LocationRepo) Reverse(ctx context.Context, objectPoint geojson.Point, objectID uint64) (uint64, domain.ReversLocationIDsRaw, error) {
	operation := "Location.georepository.ReverseWithID"

	query := `
		WITH point_geom AS (
			SELECT ST_SetSRID(ST_MakePoint($1, $2), 4326) AS geom
		)
		SELECT
			ab.administrative_id,
			ab.type
		FROM point_geom pg
		LEFT JOIN administrative_boundaries ab ON ST_Intersects(ab.geometry, pg.geom)
		LIMIT 6
	`
	lon := objectPoint[0]
	lat := objectPoint[1]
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
		return 0, domain.ReversLocationIDsRaw{}, errors.NewDatabaseError(err, "error executing reverse geocode query with coordinates")
	}
	defer rows.Close()

	// Initialize a new ReversLocationRaw to store combined results
	var combinedInfo domain.ReversLocationIDsRaw
	rowCount := 0

	// Process all rows and combine the results
	for rows.Next() {
		rowCount++
		var rowInfo struct {
			ID   int
			Type string
		}
		err = rows.Scan(
			&rowInfo.ID,
			&rowInfo.Type,
		)
		if err != nil {
			r.logger.Error("Failed to scan result",
				zap.Error(err),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return 0, domain.ReversLocationIDsRaw{}, errors.NewDatabaseError(
				err,
				"failed to scan reverse geocode result")
		}

		// Combine valid data from this row into our combined result
		if rowInfo.Type == "country" {
			combinedInfo.CountryID = &rowInfo.ID
		}
		if rowInfo.Type == "region" {
			combinedInfo.RegionID = &rowInfo.ID
		}
		if rowInfo.Type == "province" {
			combinedInfo.ProvinceID = &rowInfo.ID
		}
		if rowInfo.Type == "city" {
			combinedInfo.CountryID = &rowInfo.ID
		}
		if rowInfo.Type == "district" {
			combinedInfo.DistrictID = &rowInfo.ID
		}
		if rowInfo.Type == "neighborhood" {
			combinedInfo.CountryID = &rowInfo.ID
		}
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Error iterating over result rows",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return 0, domain.ReversLocationIDsRaw{}, errors.NewDatabaseError(err, "error iterating over reverse geocode results")
	}

	if rowCount == 0 {
		r.logger.Warn("No location found for coordinates",
			zap.Float64("lon", lon),
			zap.Float64("lat", lat),
		)
		return 0, domain.ReversLocationIDsRaw{}, errors.NewNotFoundError(
			errors.ErrEmptyResult,
			fmt.Sprintf("no administrative area found for point: %v", objectPoint),
		)
	}

	// Check if we have at least one non-nil field in our combined result
	hasData := combinedInfo.CountryID != nil || combinedInfo.RegionID != nil ||
		combinedInfo.ProvinceID != nil || combinedInfo.CityID != nil

	if !hasData {
		r.logger.Warn("No valid administrative data found in results",
			zap.Float64("lon", lon),
			zap.Float64("lat", lat),
		)
		return 0, domain.ReversLocationIDsRaw{}, errors.NewNotFoundError(
			errors.ErrEmptyResult,
			fmt.Sprintf("no valid administrative data found for point: %v", objectPoint),
		)
	}

	r.logger.Debug("Successfully combined reverse geocode results",
		zap.Int("rows_processed", rowCount),
		zap.Float64("lon", lon),
		zap.Float64("lat", lat),
	)

	return objectID, combinedInfo, nil

}
