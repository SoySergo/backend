package category

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

type Repository interface {
	GetAllTranslations(ctx context.Context, categoryID int) (*[]translator.TranslationField, error)
}

type pgRepo struct {
	db     *database.PostgresDB
	redis  *redis.Client
	logger *zap.Logger
}

func NewCategoryRepository(
	db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger) Repository {
	return &pgRepo{db: db, redis: redis, logger: logger}
}

func (r *pgRepo) GetAllTranslations(ctx context.Context, categoryID int) (*[]translator.TranslationField, error) {
	operation := "Category.Repository.GetAllTranslations"
	var result []translator.TranslationField

	cacheKey := fmt.Sprintf("translations:category:%d", categoryID)

	// 2) Пытаемся достать из кэша.
	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		// 2a) Redis.Get вернул значение → кеш-хит
		if err := json.Unmarshal([]byte(cachedJSON), &result); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return &result, nil
		}
		// 2b) Если не смогли распарсить JSON — логируем и падаем в DB
		r.logger.Warn("cache unmarshal failed, will reload from DB", zap.Error(err))
	}

	query := `
        SELECT id, language, name
        FROM translate_categories
        WHERE category_id = $1`
	rows, err := r.db.Pool.Query(ctx, query, categoryID)
	if err != nil {
		r.logger.Error("DB query failed",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "failed to fetch translations")
	}
	defer rows.Close()

	for rows.Next() {
		var t translator.TranslationField

		if err := rows.Scan(&t.ID, &t.Language, &t.Name); err != nil {
			r.logger.Warn("row scan failed, skipping", zap.Error(err))
			continue
		}
		result = append(result, t)
	}
	if err := rows.Err(); err != nil {
		r.logger.Error("row iteration error", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "row iteration failed")
	}

	marshaled, err := json.Marshal(result)
	if err != nil {
		r.logger.Warn("failed to marshal translations for cache", zap.Error(err))
		return &result, nil
	}
	// TTL можно выставить по желанию, здесь — час
	if err := r.redis.Set(ctx, cacheKey, marshaled, time.Hour*24*30).Err(); err != nil {
		r.logger.Warn("failed to set translations cache", zap.String("key", cacheKey), zap.Error(err))
	}

	return &result, nil
}
