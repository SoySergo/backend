package attributes

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	"go.uber.org/zap"
)

func (r *pgRepo) GetIdsTypeName(
	ctx context.Context,
	attrs []attributesModels.AttributeTypeName,
) (
	*IdsResp, error,
) {
	const operation = "attributes.GetIdsTypeNames"
	start := time.Now()

	if len(attrs) == 0 {
		return &IdsResp{}, nil
	}

	// Формирую ключи
	cacheKeys := make([]string, len(attrs))
	for i, attr := range attrs {
		cacheKeys[i] = fmt.Sprintf("attribute:type:%s:name:%s", attr.Type, attr.Name)
	}

	// Получаю пачку атрибутов из кэша
	cachedResults, err := r.redis.MGet(ctx, cacheKeys...).Result()
	if err != nil {
		r.logger.Warn("failed to batch read from Redis",
			zap.Error(err),
			zap.String("operation", operation))
	}

	found := make([]attributesModels.Attribute, 0, len(attrs))
	notFoundAttrs := make([]attributesModels.AttributeTypeName, 0)
	nameToID := make(map[attributesModels.AttributeTypeName]attributesModels.Attribute)

	// Разбор кэша
	for i, val := range cachedResults {
		attrKey := attrs[i]

		if val == nil {
			notFoundAttrs = append(notFoundAttrs, attrKey)
			continue
		}

		strVal, ok := val.(string)
		if !ok {
			r.logger.Warn("unexpected cache type", zap.Any("val", val))
			notFoundAttrs = append(notFoundAttrs, attrKey)
			continue
		}

		id, err := strconv.Atoi(strVal)
		if err != nil {
			r.logger.Warn("failed to parse cached ID",
				zap.String("value", strVal),
				zap.Error(err),
			)
			notFoundAttrs = append(notFoundAttrs, attrKey)
			continue
		}

		attr := attributesModels.Attribute{
			ID:   id,
			Type: attrKey.Type,
			Name: attrKey.Name,
		}
		found = append(found, attr)
		nameToID[attrKey] = attr

		r.logger.Debug("GetIdsTypeName", zap.Any("Detected attributes in cache: ", attr))
	}

	if len(notFoundAttrs) > 0 {
		types := make([]string, 0, len(notFoundAttrs))
		names := make([]string, 0, len(notFoundAttrs))
		for _, attr := range notFoundAttrs {
			types = append(types, attr.Type)
			names = append(names, attr.Name)
		}
		r.logger.Debug("GetIdsTypeName",
			zap.Any("No detected attributes in cache: ", notFoundAttrs),
			zap.Int("Length: ", len(notFoundAttrs)))

		query := `SELECT id, type, name FROM attributes WHERE (type, name) IN (SELECT * FROM UNNEST($1::text[], $2::text[]))`
		rows, err := r.db.Pool.Query(ctx, query, types, names)
		if err != nil {
			r.logger.Error("DB query failed",
				zap.Error(err),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(err, "failed to fetch attributes by type and name")
		}
		defer rows.Close()

		foundAttrMap := make(map[attributesModels.AttributeTypeName]attributesModels.Attribute)
		cachePairs := make([]interface{}, 0)

		for rows.Next() {
			var id int
			var attrType, name string
			if err := rows.Scan(&id, &attrType, &name); err != nil {
				r.logger.Warn("row scan failed", zap.Error(err))
				continue
			}

			attr := attributesModels.Attribute{
				ID:   id,
				Type: attrType,
				Name: name,
			}
			attrKey := attributesModels.AttributeTypeName{Type: attrType, Name: name}

			r.logger.Debug("GetIdsTypeName",
				zap.Any("Detected attribute in db: ", attr))

			found = append(found, attr)
			foundAttrMap[attrKey] = attr
			nameToID[attrKey] = attr

			cacheKey := fmt.Sprintf("attribute:type:%s:name:%s", attrType, name)
			cachePairs = append(cachePairs, cacheKey, strconv.Itoa(id))

			r.logger.Debug("GetIdsTypeName",
				zap.String("Add to collection to save to cache: ", cacheKey))
		}

		if len(cachePairs) > 0 {
			r.logger.Debug("GetIdsTypeName",
				zap.Int("Save batch to cache: ", len(cachePairs)))

			err := r.redis.MSet(ctx, cachePairs...).Err()
			if err != nil {
				r.logger.Warn("failed to cache batch attributes", zap.Error(err))
			}
			for i := 0; i < len(cachePairs); i += 2 {
				key := cachePairs[i].(string)
				_ = r.redis.Expire(ctx, key, 24*time.Hour*30)
			}
		}

		notFound := make([]attributesModels.Attribute, 0)
		for _, attr := range notFoundAttrs {
			if _, ok := foundAttrMap[attr]; !ok {
				notFound = append(notFound, attributesModels.Attribute{
					ID:   0,
					Type: attr.Type,
					Name: attr.Name,
				})
			}
		}
		r.logger.Debug("GetIdsTypeName",
			zap.Int("Not found: ", len(notFound)))

		metrics.ObserveDBQuery(operation, time.Since(start), nil)
		return &IdsResp{
			Found:    found,
			NotFound: notFound,
		}, nil
	}

	metrics.ObserveDBQuery(operation, time.Since(start), nil)
	return &IdsResp{
		Found:    found,
		NotFound: []attributesModels.Attribute{},
	}, nil
}
