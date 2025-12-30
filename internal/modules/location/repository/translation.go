package location

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"go.uber.org/zap"
)

func (r *LocationRepo) AdministrativeAllTranslations(ctx context.Context, adminID int) ([]translator.TranslationField, error) {

	r.logger.Debug("Start admin operation")
	operation := "Location.Repository.AdministrativeAllTranslations"
	var result []translator.TranslationField

	cacheKey := fmt.Sprintf("administrative:%d:translations", adminID)

	// 2) Пытаемся достать из кэша.
	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		// 2a) Redis.Get вернул значение → кеш-хит
		if err := json.Unmarshal([]byte(cachedJSON), &result); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return result, nil
		}
		// 2b) Если не смогли распарсить JSON — логируем и падаем в DB
		r.logger.Warn("cache unmarshal failed, will reload from DB", zap.Error(err))
	}

	r.logger.Debug("Get admin in db", zap.Int("id", adminID))
	query := `
        SELECT id, language, name
        FROM translate_administrative
        WHERE administrative_id = $1`

	rows, err := r.db.Pool.Query(ctx, query, adminID)

	if err != nil {
		r.logger.Error("DB query failed",
			zap.Error(err),
			zap.String("operation", operation),
			zap.Any("Rows", rows),
		)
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
		return result, nil
	}
	// TTL можно выставить по желанию, здесь — час
	if err := r.redis.Set(ctx, cacheKey, marshaled, time.Hour*24*30).Err(); err != nil {
		r.logger.Warn("failed to set translations cache", zap.String("key", cacheKey), zap.Error(err))
	}

	return result, nil
}

func (r *LocationRepo) AdministrativeBatchTranslations(
	ctx context.Context,
	adminIDs map[int]string,
) (map[utils.TranslateMapKey]string, error) {

	const operation = "Location.Repository.AdministrativeBatchTranslations"
	result := make(map[utils.TranslateMapKey]string)

	// 1. Подготовим ключи для кэша
	cacheKeys := make([]string, 0, len(adminIDs))
	cacheKeyToAdminID := make(map[string]int)

	for id := range adminIDs {
		cacheKey := fmt.Sprintf("administrative:%d:translations", id)
		cacheKeys = append(cacheKeys, cacheKey)
		cacheKeyToAdminID[cacheKey] = id
	}

	// 2. MGET из Redis
	cachedResults, err := r.redis.MGet(ctx, cacheKeys...).Result()
	if err != nil {
		r.logger.Warn("Redis MGET failed", zap.Error(err))
	}

	missingAdminIDs := make([]int, 0)

	for i, raw := range cachedResults {
		cacheKey := cacheKeys[i]
		adminID := cacheKeyToAdminID[cacheKey]

		if raw == nil {
			missingAdminIDs = append(missingAdminIDs, adminID)
			continue
		}
		var fields []translator.TranslationField
		if err := json.Unmarshal([]byte(raw.(string)), &fields); err != nil {
			r.logger.Warn("cache unmarshal failed", zap.Int("admin_id", adminID), zap.Error(err))
			missingAdminIDs = append(missingAdminIDs, adminID)
			continue
		}
		for _, f := range fields {
			result[utils.TranslateMapKey{ID: f.ID, Language: f.Language}] = f.Name
		}
	}

	// 3. Загружаем из БД недостающие
	if len(missingAdminIDs) > 0 {
		r.logger.Debug(
			"AdministrativeBatchTranslations",
			zap.Int("No detected translate in cache: ", len(missingAdminIDs)),
		)

		query := `
			SELECT administrative_id, language, name
			FROM translate_administrative
			WHERE administrative_id = ANY($1)
		`
		rows, err := r.db.Pool.Query(ctx, query, missingAdminIDs)
		if err != nil {
			r.logger.Error("DB query failed",
				zap.Error(err),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(err, "failed to fetch batch translations")
		}
		defer rows.Close()

		cacheBuffer := make(map[int][]translator.TranslationField)

		for rows.Next() {
			var (
				adminID int
				lang    string
				name    string
			)
			if err := rows.Scan(&adminID, &lang, &name); err != nil {
				r.logger.Warn("row scan failed", zap.Error(err))
				continue
			}
			result[utils.TranslateMapKey{ID: adminID, Language: lang}] = name
			cacheBuffer[adminID] = append(cacheBuffer[adminID], translator.TranslationField{
				ID:       adminID,
				Language: lang,
				Name:     name,
			})
		}
		if err := rows.Err(); err != nil {
			r.logger.Error("row iteration error", zap.Error(err))
			return nil, errors.NewDatabaseError(err, "row iteration failed")
		}

		// 4. Запись в Redis
		for adminID, fields := range cacheBuffer {
			cacheKey := fmt.Sprintf("administrative:%d:translations", adminID)
			marshaled, err := json.Marshal(fields)
			if err != nil {
				r.logger.Warn("marshal error", zap.Int("admin_id", adminID), zap.Error(err))
				continue
			}
			if err := r.redis.Set(ctx, cacheKey, marshaled, time.Hour*24*30).Err(); err != nil {
				r.logger.Warn("failed to update redis cache", zap.String("key", cacheKey), zap.Error(err))
			}
		}
	}

	return result, nil
}

func (r *LocationRepo) GetAdministrative(ctx context.Context, adminID int) (locationModels.AddressField, error) {

	operation := "Location.Repository.AdministrativeAllTranslations"
	var result locationModels.AddressField

	cacheKey := fmt.Sprintf("administrative:%d:original", adminID)

	// 2) Пытаемся достать из кэша.
	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		// 2a) Redis.Get вернул значение → кеш-хит
		if err := json.Unmarshal([]byte(cachedJSON), &result); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return result, nil
		}
		// 2b) Если не смогли распарсить JSON — логируем и падаем в DB
		r.logger.Warn("cache unmarshal failed, will reload from DB", zap.Error(err))
	}

	query := `
        SELECT id, name
        FROM administrative
        WHERE id = $1`

	err = r.db.Pool.QueryRow(ctx, query, adminID).Scan(&result.ID, &result.Name)
	if err != nil {
		r.logger.Error("DB query failed",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return result, errors.NewDatabaseError(err, "failed to fetch translations")
	}

	marshaled, err := json.Marshal(result)
	if err != nil {
		r.logger.Warn("failed to marshal translations for cache", zap.Error(err))
		return result, nil
	}

	if err := r.redis.Set(ctx, cacheKey, marshaled, time.Hour*24*30).Err(); err != nil {
		r.logger.Warn("failed to set cache", zap.String("key", cacheKey), zap.Error(err))
	}

	return result, nil
}
