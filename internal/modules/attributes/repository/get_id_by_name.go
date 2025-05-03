package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (r *pgRepo) GetIdByName(ctx context.Context, name string) (int, error) {
	const operation = "attributes.GetIdByName"
	start := time.Now()

	cacheKey := fmt.Sprintf("attribute:name:%s", name)

	// Попытка получить из Redis
	cachedID, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		id, parseErr := strconv.Atoi(cachedID)
		if parseErr == nil {
			r.logger.Debug("cache hit",
				zap.String("operation", operation),
				zap.String("name", name),
				zap.Int("id", id),
			)

			metrics.ObserveDBQuery(operation, time.Since(start), nil)
			return id, nil
		}
		// если не парсится — логируем, но идем дальше
		r.logger.Warn("failed to parse cached ID",
			zap.String("cache_value", cachedID),
			zap.Error(parseErr),
		)
	}

	// Если кэш не сработал — идем в БД
	query := `SELECT id FROM attributes WHERE name = $1`

	var id int
	err = r.db.Pool.QueryRow(ctx, query, name).Scan(&id)

	metrics.ObserveDBQuery(operation, time.Since(start), err)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			appErr := errors.NewNotFoundError(
				errors.ErrEmptyResult,
				fmt.Sprintf("attribute '%s' not found", name))

			r.logger.Debug("attribute not found",
				zap.String("operation", operation),
				zap.String("name", name),
			)

			return 0, appErr
		}

		appErr := errors.NewDatabaseError(err, "failed to query attribute")
		metrics.ObserveError(string(appErr.Type), operation)
		r.logger.Error("DB query failed",
			zap.String("operation", operation),
			zap.String("name", name),
			zap.Error(appErr),
		)
		return 0, appErr
	}

	// Кладем в Redis
	err = r.redis.Set(ctx, cacheKey, strconv.Itoa(id), 24*time.Hour*30).Err()
	if err != nil {
		r.logger.Warn("failed to cache attribute Name",
			zap.String("operation", operation),
			zap.String("name", name),
			zap.Error(err),
		)
	}

	// Успешный результат
	r.logger.Debug("attribute Name resolved",
		zap.String("operation", operation),
		zap.String("name", name),
		zap.Int("id", id),
	)

	return id, nil
}
