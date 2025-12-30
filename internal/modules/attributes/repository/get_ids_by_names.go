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

type IdsResp struct {
	Found    []attributesModels.Attribute
	NotFound []attributesModels.Attribute
}

func (r *pgRepo) GetIdsByNames(ctx context.Context, names []string) (*IdsResp, error) {
	const operation = "attributes.GetIdsByNames"
	start := time.Now()

	if len(names) == 0 {
		return &IdsResp{}, nil
	}

	cacheKeys := make([]string, len(names))
	nameToKey := make(map[string]string, len(names))
	for i, name := range names {
		key := fmt.Sprintf("attribute:name:%s", name)
		cacheKeys[i] = key
		nameToKey[name] = key
	}

	// Batch get from Redis
	cachedResults, err := r.redis.MGet(ctx, cacheKeys...).Result()
	if err != nil {
		r.logger.Warn("failed to batch read from Redis",
			zap.Error(err),
			zap.String("operation", operation))
	}

	found := make([]attributesModels.Attribute, 0, len(names))
	notFoundNames := make([]string, 0)
	nameToID := make(map[string]attributesModels.Attribute)

	// Заполняем not found и found
	for i, val := range cachedResults {
		if val == nil {
			notFoundNames = append(notFoundNames, names[i])
			continue
		}

		strVal, ok := val.(string)
		if !ok {
			r.logger.Warn("unexpected cache type", zap.Any("val", val))
			notFoundNames = append(notFoundNames, names[i])
			continue
		}

		id, err := strconv.Atoi(strVal)
		if err != nil {
			r.logger.Warn("failed to parse cached ID",
				zap.String("value", strVal),
				zap.Error(err),
			)
			notFoundNames = append(notFoundNames, names[i])
			continue
		}

		// Создаем Attribute и добавляем в found
		attr := attributesModels.Attribute{
			ID:   id,
			Name: names[i],
		}
		found = append(found, attr)
		nameToID[names[i]] = attr
	}

	// Если что-то не найдено в кэше — тянем из БД
	if len(notFoundNames) > 0 {
		query := `SELECT id, name FROM attributes WHERE name = ANY($1)`
		rows, err := r.db.Pool.Query(ctx, query, notFoundNames)
		if err != nil {
			r.logger.Error("DB query failed",
				zap.Error(err),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(err, "failed to fetch attributes by names")

		}
		defer rows.Close()

		foundNamesSet := make(map[string]struct{})
		cachePairs := make([]interface{}, 0)

		for rows.Next() {
			var id int
			var name string
			if err := rows.Scan(&id, &name); err != nil {
				r.logger.Warn("row scan failed", zap.Error(err))
				continue
			}
			// Создаем Attribute и добавляем в found
			attr := attributesModels.Attribute{
				ID:   id,
				Name: name,
			}
			found = append(found, attr)
			nameToID[name] = attr
			foundNamesSet[name] = struct{}{}

			// Готовим кэш для записи
			cacheKey := fmt.Sprintf("attribute:name:%s", name)
			cachePairs = append(cachePairs, cacheKey, strconv.Itoa(id))
		}

		// Сохраняем в Redis найденные
		if len(cachePairs) > 0 {
			err := r.redis.MSet(ctx, cachePairs...).Err()
			if err != nil {
				r.logger.Warn("failed to cache batch attributes", zap.Error(err))
			}
			for i := 0; i < len(cachePairs); i += 2 {
				key := cachePairs[i].(string)
				r.redis.Expire(ctx, key, 24*time.Hour*30)
			}
		}

		// Определяем кого не нашли ни в кэше, ни в БД
		notFound := make([]attributesModels.Attribute, 0)
		for _, name := range notFoundNames {
			if _, ok := foundNamesSet[name]; !ok {
				// Добавляем в notFound как пустой аттрибут
				notFound = append(notFound, attributesModels.Attribute{
					ID:   0, // маркер 0 для не найденных
					Name: name,
				})
			}
		}

		metrics.ObserveDBQuery(operation, time.Since(start), nil)
		return &IdsResp{
			Found:    found,
			NotFound: notFound,
		}, nil
	}

	metrics.ObserveDBQuery(operation, time.Since(start), nil)
	return &IdsResp{
		Found:    found,
		NotFound: []attributesModels.Attribute{}, // Если ничего не найдено в кэше и БД
	}, nil
}
