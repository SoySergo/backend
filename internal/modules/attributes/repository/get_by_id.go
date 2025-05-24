package attributes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	attributes "github.com/SoySergo/backend/internal/modules/attributes/domain"

	"go.uber.org/zap"
)

func (r *pgRepo) GetById(ctx context.Context, id int, lang string) (*attributes.AttributeTranslated, error) {
	start := time.Now()

	cacheKey := fmt.Sprintf("attribute:id:%d:lang:%s", id, lang)

	// 1. Попытка получить из Redis
	cached, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var result attributes.AttributeTranslated
		if err := json.Unmarshal([]byte(cached), &result); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return &result, nil
		}
	}

	// 2. Запрос с JOIN
	query := `
		SELECT a.id, a.name, t.id, t.language, t.name
		FROM attributes a
		JOIN translate_attributes t ON t.attributes_id = a.id
		WHERE a.id = $1 AND t.language = $2
	`
	var result attributes.AttributeTranslated

	err = r.db.Pool.QueryRow(ctx, query, id, lang).Scan(
		&result.ID,
		&result.Name,
		&result.Translation.ID,
		&result.Translation.Language,
		&result.Translation.Name,
	)
	if err != nil {
		r.logger.Error("attribute with translation not found",
			zap.Int("id", id),
			zap.String("lang", lang),
			zap.Error(err),
		)
		metrics.ObserveError("DATABASE", "Attributes.GetById")
		return nil, errors.NewNotFoundError(err, "attribute or translation not found")
	}

	// 3. Кешируем результат
	data, err := json.Marshal(result)
	if err == nil {
		err = r.redis.Set(ctx, cacheKey, data, time.Hour*24*30).Err() // кэш на 30 дней
		if err != nil {
			r.logger.Warn("failed to set cache", zap.Error(err))
		}
	}

	metrics.ObserveDBQuery("attributes.GetById", time.Since(start), nil)
	return &result, nil
}
