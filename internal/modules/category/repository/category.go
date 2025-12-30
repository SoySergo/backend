package category

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

type Repository interface {
	GetAllTranslations(ctx context.Context, categoryID int) (map[string]string, error)
	GetHouseTypeAllTranslations(ctx context.Context, houseID int) ([]categoryDomain.TranslateHouseType, error)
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

func (r *pgRepo) GetAllTranslations(ctx context.Context, categoryID int) (map[string]string, error) {
	operation := "Category.Repository.GetAllTranslations"
	translations := make(map[string]string)

	cacheKey := fmt.Sprintf("translations:category:%d", categoryID)

	// 1. Пытаемся достать из кеша
	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if err := json.Unmarshal([]byte(cachedJSON), &translations); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return translations, nil
		}
		r.logger.Warn("cache unmarshal failed, will reload from DB", zap.Error(err))
	}

	// 2. Запрос к БД
	query := `
        SELECT language, name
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
		var lang, name string
		if err := rows.Scan(&lang, &name); err != nil {
			r.logger.Warn("row scan failed, skipping", zap.Error(err))
			continue
		}
		translations[lang] = name
	}
	if err := rows.Err(); err != nil {
		r.logger.Error("row iteration error", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "row iteration failed")
	}

	// 3. Сохраняем в кеш
	marshaled, err := json.Marshal(translations)
	if err != nil {
		r.logger.Warn("failed to marshal translations for cache", zap.Error(err))
		return translations, nil
	}
	if err := r.redis.Set(ctx, cacheKey, marshaled, time.Hour*24*30).Err(); err != nil {
		r.logger.Warn("failed to set translations cache", zap.String("key", cacheKey), zap.Error(err))
	}

	return translations, nil
}

func (r *pgRepo) GetHouseTypeAllTranslations(ctx context.Context, houseID int) ([]categoryDomain.TranslateHouseType, error) {
	operation := "Category.Repository.GetHouseAllTranslations"
	var translations []categoryDomain.TranslateHouseType

	cacheKey := fmt.Sprintf("translations:house:%d", houseID)

	// 1. Пытаемся достать из кеша
	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if err := json.Unmarshal([]byte(cachedJSON), &translations); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return translations, nil
		}
		r.logger.Warn("cache unmarshal failed, will reload from DB", zap.Error(err))
	}

	// 2. Запрос к БД
	query := `
        SELECT language, name, description
        FROM translate_house_type
        WHERE id = $1`
	rows, err := r.db.Pool.Query(ctx, query, houseID)
	if err != nil {
		r.logger.Error("DB query failed",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "failed to fetch translations")
	}
	defer rows.Close()

	for rows.Next() {
		var translation categoryDomain.TranslateHouseType

		if err := rows.Scan(&translation.Language, &translation.Name, &translation.Description); err != nil {
			r.logger.Warn("row scan failed, skipping", zap.Error(err))
			continue
		}
		translations = append(translations, translation)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("row iteration error", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "row iteration failed")
	}

	// 3. Сохраняем в кеш
	marshaled, err := json.Marshal(translations)
	if err != nil {
		r.logger.Warn("failed to marshal translations for cache", zap.Error(err))
		return translations, nil
	}
	if err := r.redis.Set(ctx, cacheKey, marshaled, time.Hour*24*30).Err(); err != nil {
		r.logger.Warn("failed to set translations cache", zap.String("key", cacheKey), zap.Error(err))
	}

	return translations, nil
}
