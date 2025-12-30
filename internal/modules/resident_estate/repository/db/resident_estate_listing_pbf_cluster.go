package residentEstateRepoDB

import (
	"context"
	"fmt"
	"math"
	"strings"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	locationDomainUtils "github.com/SoySergo/backend/internal/modules/location/domain/utils"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	"go.uber.org/zap"
)

// Метод для получения кластеризованных объектов в формате PBF для высоких зумов
func (r *ResidentEstateRepo) GetResidentEstatesClusteredPBF(
	ctx context.Context,
	tileBounds locationDomainUtils.TileBounds,
	filters filterDomain.ResidentEstateFiltersFool,
	markers []*markerDomain.Marker,
	zoomLevel int,
) ([]byte, error) {

	r.logger.Info("Building clustered PBF query for resident estates",
		zap.Any("tileBounds", tileBounds),
		zap.Any("filters", filters),
		zap.Int("zoomLevel", zoomLevel))

	qb := NewBaseQueryBuilder(r.logger)

	// Определяем размер кластера в зависимости от зума
	clusterSize := r.calculateClusterSize(zoomLevel)

	// Начинаем строить запрос
	r.buildTileBoundsQuery(qb, tileBounds)
	r.buildGeometryFiltersQuery(qb, filters.Geometry)
	r.buildClusteredMainQuery(qb, filters, markers, clusterSize)

	query, args := qb.Build()

	r.logger.Debug("Executing clustered PBF query",
		zap.String("final_query", query),
		zap.Float64("cluster_size", clusterSize))

	var mvtData []byte
	var count int64

	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&mvtData, &count)
	if err != nil {
		r.logger.Error("Failed to execute clustered PBF query", zap.Error(err))
		return nil, fmt.Errorf("failed to execute clustered PBF query: %w", err)
	}

	r.logger.Info("Successfully retrieved clustered PBF data",
		zap.Int("mvt_size_bytes", len(mvtData)),
		zap.Int64("total_count", count))

	return mvtData, nil
}

// Вычисляет размер кластера в зависимости от уровня зума
func (r *ResidentEstateRepo) calculateClusterSize(zoomLevel int) float64 {
	// Настраиваемый масштаб по зумам
	switch {
	case zoomLevel <= 3:
		return 5.0 // кластер охватывает очень большую территорию (~500 км)
	// case zoomLevel <= 5:
	// 	return 1.0 // ~100 км
	case zoomLevel <= 7:
		return 1 // ~100 км
	case zoomLevel <= 8:
		return 0.3 // ~20 км
	case zoomLevel <= 9:
		return 0.05 // ~5 км
	case zoomLevel <= 10:
		return 0.03 // ~5 км
	default:
		// От зума 10 и выше — логарифмическое уменьшение, как раньше
		baseZoom := 11
		baseClusterSize := 0.01 // ~1 км
		factor := math.Pow(2, float64(zoomLevel-baseZoom))
		return baseClusterSize / factor
	}
}

func (r *ResidentEstateRepo) buildClusteredMainQuery(
	qb *BaseQueryBuilder,
	filters filterDomain.ResidentEstateFiltersFool,
	markers []*markerDomain.Marker,
	clusterSize float64,
) {
	lang := "es"
	if filters.Lang != "" {
		lang = filters.Lang
	}

	// Сначала получаем отфильтрованные данные
	qb.AddPart("filtered_estates AS (")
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
		r.location,
		ST_X(r.location) AS lon,
		ST_Y(r.location) AS lat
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

	// Создаем кластеры
	r.buildClusteringQuery(qb, clusterSize)

	// Финальная обработка
	r.buildFinalClusteredQuery(qb, filters)
}

func (r *ResidentEstateRepo) buildClusteringQuery(qb *BaseQueryBuilder, clusterSize float64) {
	clusterSizeArg := qb.AddArg(clusterSize)

	qb.AddPart("clustered_estates AS (")
	qb.AddPart("SELECT")
	qb.AddPart("CASE")
	qb.AddPart("WHEN COUNT(*) = 1 THEN")
	qb.AddPart("jsonb_build_object(")
	qb.AddPart("'type', 'single',")
	qb.AddPart("'id', MIN(id)::text,")
	qb.AddPart("'title', MIN(title),")
	qb.AddPart("'slug', MIN(slug),")
	qb.AddPart("'transport', MIN(transport),")
	qb.AddPart("'price', MIN(price),")
	qb.AddPart("'area', MIN(area),")
	qb.AddPart("'rooms', MIN(rooms),")
	qb.AddPart("'preview_media', MIN(preview_media),")
	qb.AddPart("'category_id', MIN(category_id),")
	qb.AddPart("'owner_id', MIN(owner_id)")
	qb.AddPart(")")
	qb.AddPart("ELSE")
	qb.AddPart("jsonb_build_object(")
	qb.AddPart("'type', 'cluster',")
	qb.AddPart("'count', COUNT(*),")
	qb.AddPart("'avg_price', ROUND(AVG(price)::numeric, 2),")
	qb.AddPart("'min_price', MIN(price),")
	qb.AddPart("'max_price', MAX(price),")
	qb.AddPart("'avg_area', ROUND(AVG(area)::numeric, 2),")
	qb.AddPart("'categories', array_agg(DISTINCT category_id),")
	qb.AddPart("'room_counts', array_agg(DISTINCT rooms ORDER BY rooms),")
	qb.AddPart("'sample_titles', array_agg(title ORDER BY price DESC )")
	qb.AddPart(")")
	qb.AddPart("END AS properties,")
	qb.AddPart("ST_SetSRID(ST_MakePoint(AVG(lon), AVG(lat)), 4326) AS cluster_location,")
	qb.AddPart("COUNT(*) AS item_count")
	qb.AddPart("FROM filtered_estates")
	qb.AddPart("GROUP BY")
	qb.AddPart(fmt.Sprintf("FLOOR(lon / $%d), FLOOR(lat / $%d)", clusterSizeArg, clusterSizeArg))
	qb.AddPart("),")
}

func (r *ResidentEstateRepo) buildFinalClusteredQuery(qb *BaseQueryBuilder, filters filterDomain.ResidentEstateFiltersFool) {
	// Подготавливаем сортировку
	sortField := "item_count"
	sortOrder := "DESC"

	if filters.Sort != "" {
		switch filters.Sort {
		case "price":
			sortField = "CASE WHEN properties->>'type' = 'single' THEN (properties->>'price')::numeric ELSE (properties->>'avg_price')::numeric END"
		case "area":
			sortField = "CASE WHEN properties->>'type' = 'single' THEN (properties->>'area')::numeric ELSE (properties->>'avg_area')::numeric END"
		default:
			sortField = "item_count"
		}
	}
	if filters.SortOrder != "" {
		sortOrder = strings.ToUpper(filters.SortOrder)
	}

	qb.AddPart("with_mvt_geom AS (")
	qb.AddPart("SELECT")
	qb.AddPart("properties,")
	qb.AddPart("item_count,")
	qb.AddPart("COUNT(*) OVER () AS total_clusters,")
	qb.AddPart("SUM(item_count) OVER () AS total_items,")
	qb.AddPart("ST_AsMVTGeom(cluster_location, tb.geom, 4096, 256, true) AS geom")
	qb.AddPart("FROM clustered_estates")
	qb.AddPart("CROSS JOIN tile_bounds tb")
	qb.AddPart("WHERE ST_Intersects(cluster_location, tb.geom)")
	qb.AddPart(fmt.Sprintf("ORDER BY %s %s", sortField, sortOrder))
	qb.AddPart(")")

	// Финальный SELECT - без точки с запятой в конце, так как это часть CTE
	qb.AddPart("SELECT")
	qb.AddPart("ST_AsMVT(with_mvt_geom, 'clustered_real_estate', 4096, 'geom') AS mvt,")
	qb.AddPart("COALESCE(MAX(total_items), 0) AS total_count")
	qb.AddPart("FROM with_mvt_geom")
}
