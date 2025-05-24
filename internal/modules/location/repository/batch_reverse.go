package location

import (
	"context"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	domain "github.com/SoySergo/backend/internal/modules/location/domain"

	"github.com/paulmach/orb/geojson"
	"go.uber.org/zap"
)

// NewBatchReverseWithIDs выполняет обратное геокодирование с сохранением идентификаторов объектов
func (r *LocationRepo) BatchReverseWithIDs(ctx context.Context, objectPoints map[uint64]geojson.Point) (map[uint64]domain.ReversLocationRaw, error) {

	start := time.Now()

	const operation = "Location.georepository.BatchReverseWithIDs"
	const maxPoints = 100

	result := make(map[uint64]domain.ReversLocationRaw)

	if len(objectPoints) == 0 {
		return nil, errors.NewBadRequestError(errors.ErrEmptyResult, "empty coordinates array provided")
	}
	if len(objectPoints) > maxPoints {
		return nil, errors.NewBadRequestError(errors.ErrEmptyResult, fmt.Sprintf("too many points requested: %d (max allowed: %d)", len(objectPoints), maxPoints))
	}

	// --- Формируем VALUES с порядком ---
	query := `
	WITH input_points AS (
		SELECT * FROM (VALUES
	`
	var objectIDs []uint64
	i := 0

	for objectID, point := range objectPoints {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("(%d, %f, %f)", objectID, point[0], point[1])
		objectIDs = append(objectIDs, objectID)
		i++
	}

	// Использование прямого запроса без параметров, как в предоставленном примере
	query += `
		) AS t(object_id, lon, lat)
	)
	SELECT
		p.object_id,
		country.id AS country_id,
		country.name AS country_name,
		region.id AS region_id,
		region.name AS region_name,
		province.id AS province_id,
		province.name AS province_name,
		city.id AS city_id,
		city.name AS city_name,
		district.id AS district_id,
		district.name AS district_name,
		neighborhood.id AS neighborhood_id,
		neighborhood.name AS neighborhood_name
	FROM 
		input_points p
		-- Определяем город по геометрии
		LEFT JOIN LATERAL (
			SELECT a.id, a.name, a.parent_id
			FROM administrative_boundaries ab
			JOIN administrative a ON a.id = ab.administrative_id
			WHERE ab.type = 'city'
			AND ST_Intersects(ab.geometry, ST_SetSRID(ST_MakePoint(p.lon, p.lat), 4326))
			ORDER BY a.id
			LIMIT 1
		) city ON true

		-- Поднимаемся вверх по иерархии: city → province → region → country
		LEFT JOIN administrative province ON province.id = city.parent_id AND province.type = 'province'
		LEFT JOIN administrative region ON region.id = province.parent_id AND region.type = 'region'
		LEFT JOIN administrative country ON country.id = region.parent_id AND country.type = 'country'

		-- Определяем район по геометрии
		LEFT JOIN LATERAL (
			SELECT a.id, a.name
			FROM administrative_boundaries ab
			JOIN administrative a ON a.id = ab.administrative_id
			WHERE ab.type = 'district'
			AND ST_Intersects(ab.geometry, ST_SetSRID(ST_MakePoint(p.lon, p.lat), 4326))
			ORDER BY a.id
			LIMIT 1
		) district ON true

		-- Определяем микрорайон по геометрии
		LEFT JOIN LATERAL (
			SELECT a.id, a.name
			FROM administrative_boundaries ab
			JOIN administrative a ON a.id = ab.administrative_id
			WHERE ab.type = 'neighborhood'
			AND ST_Intersects(ab.geometry, ST_SetSRID(ST_MakePoint(p.lon, p.lat), 4326))
			ORDER BY a.id
			LIMIT 1
		) neighborhood ON true

		ORDER BY p.object_id;
	`

	r.logger.Info("Executing batch reverse geocode query", zap.Int("points_count", len(objectPoints)))

	// Запрос выполняется без параметров
	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		r.logger.Error("DB query error", zap.Error(err), zap.String("operation", operation))
		return nil, errors.NewDatabaseError(err, "error executing batch reverse geocode query")
	}
	defer rows.Close()

	for rows.Next() {
		var objectID uint64
		var countryID, regionID, provinceID, cityID, districtID, neighborhoodID *int
		var countryName, regionName, provinceName, cityName, districtName, neighborhoodName *string

		err = rows.Scan(
			&objectID,
			&countryID, &countryName,
			&regionID, &regionName,
			&provinceID, &provinceName,
			&cityID, &cityName,
			&districtID, &districtName,
			&neighborhoodID, &neighborhoodName)
		if err != nil {
			r.logger.Error("Failed to scan row", zap.Error(err), zap.String("operation", operation))
			return nil, errors.NewDatabaseError(err, "error scanning batch reverse geocode result")
		}

		result[objectID] = domain.ReversLocationRaw{
			ReversLocationIDsRaw: domain.ReversLocationIDsRaw{
				CountryID:      countryID,
				RegionID:       regionID,
				ProvinceID:     provinceID,
				CityID:         cityID,
				DistrictID:     districtID,
				NeighborhoodID: neighborhoodID,
			},
			Country:      countryName,
			Region:       regionName,
			Province:     provinceName,
			City:         cityName,
			District:     districtName,
			Neighborhood: neighborhoodName,
		}
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Row iteration error", zap.Error(err), zap.String("operation", operation))
		return nil, errors.NewDatabaseError(err, "error iterating over batch reverse geocode results")
	}

	// Для точек без результата создаем пустые записи
	for _, objectID := range objectIDs {
		if _, ok := result[objectID]; !ok {
			result[objectID] = domain.ReversLocationRaw{}
		}
	}

	r.logger.Debug("Batch reverse geocode completed",
		zap.Int("points_requested", len(objectPoints)),
		zap.Int("points_with_data", len(result)),
	)

	r.logger.Info("REVERSE TIME COMPLETED: ", zap.Any("", time.Since(start)))

	return result, nil
}
