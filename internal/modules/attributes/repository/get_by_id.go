package attributes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"

	"go.uber.org/zap"
)

func (r *pgRepo) GetById(ctx context.Context, id int, lang string) (*attributesModels.AttributeTranslated, error) {
	start := time.Now()

	cacheKey := fmt.Sprintf("attribute:id:%d:lang:%s", id, lang)

	// 1. Попытка получить из Redis
	cached, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var result attributesModels.AttributeTranslated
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
	var result attributesModels.AttributeTranslated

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

func (r *pgRepo) GetAttributeTranslationsByIDs(ctx context.Context, ids map[int]struct{}, lang string) (map[string]attributesModels.AttributeTranslation, error) {
	result := make(map[string]attributesModels.AttributeTranslation)
	if len(ids) == 0 {
		return result, nil
	}

	placeholders := []string{}
	args := []interface{}{lang}
	i := 2

	for id := range ids {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		args = append(args, id)
		i++
	}

	query := fmt.Sprintf(`
		SELECT a.type, t.id, t.language, t.name
		FROM attributes a
		JOIN translate_attributes t ON t.attributes_id = a.id
		WHERE t.language = $1 AND a.id IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, errors.NewDatabaseError(err, "failed to fetch attribute translations by IDs")
	}
	defer rows.Close()

	for rows.Next() {
		var t attributesModels.AttributeTranslation
		var attrType string
		var id int
		if err := rows.Scan(&attrType, &id, &t.Language, &t.Name); err != nil {
			continue
		}
		t.ID = &id
		result[attrType] = t
	}

	return result, nil
}

func (r *pgRepo) GetAttributesForEstate(ctx context.Context, estateID uint64, lang string) ([]attributesModels.AttributeTranslationWithType, error) {
	cacheKey := fmt.Sprintf("estate:attributes:%d:lang:%s", estateID, lang)

	// 1. Попытка из кеша
	cached, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var cachedList []attributesModels.AttributeTranslationWithType
		if err := json.Unmarshal([]byte(cached), &cachedList); err == nil {
			r.logger.Debug("GetAttributesForEstate from cache", zap.Any("List", cachedList))
			return cachedList, nil
		}
	}

	// 2. Запрос к БД
	query := `
		SELECT a.type, t.id, t.language, t.name
		FROM attributes_resident_estate are
		JOIN attributes a ON are.attributes_id = a.id
		JOIN translate_attributes t ON t.attributes_id = a.id
		WHERE are.resident_estate_id = $1 AND t.language = $2
	`

	rows, err := r.db.Pool.Query(ctx, query, estateID, lang)
	if err != nil {
		return nil, errors.NewDatabaseError(err, "failed to fetch attributes for estate")
	}
	defer rows.Close()

	var result []attributesModels.AttributeTranslationWithType

	for rows.Next() {
		var attrType, language, name string
		var id int

		if err := rows.Scan(&attrType, &id, &language, &name); err != nil {
			continue
		}

		result = append(result, attributesModels.AttributeTranslationWithType{
			ID:       &id,
			Type:     attrType,
			Language: language,
			Name:     name,
		})
	}

	r.logger.Debug("GetAttributesForEstate from DB", zap.Any("List", result))

	// 3. Кешируем срез, а не map
	if data, err := json.Marshal(result); err == nil {
		_ = r.redis.Set(ctx, cacheKey, data, time.Hour*24*30).Err()
		r.logger.Debug("GetAttributesForEstate save to cache", zap.Any("len", len(result)))
	}

	return result, nil
}

func (r *pgRepo) GetAttributesForMultipleEstates(ctx context.Context, estateIDs map[uint64]struct{}, lang string) (map[uint64][]attributesModels.AttributeTranslationWithType, error) {
	result := make(map[uint64][]attributesModels.AttributeTranslationWithType)
	if len(estateIDs) == 0 {
		return result, nil
	}

	missed := make([]uint64, 0)

	// 1. Сначала пробуем получить из кеша
	for estateID := range estateIDs {
		cacheKey := fmt.Sprintf("estate:attributes:%d:lang:%s", estateID, lang)
		cached, err := r.redis.Get(ctx, cacheKey).Result()
		if err == nil {
			var cachedMap map[string]attributesModels.AttributeTranslation
			if err := json.Unmarshal([]byte(cached), &cachedMap); err == nil {
				for attrType, t := range cachedMap {
					result[estateID] = append(result[estateID], attributesModels.AttributeTranslationWithType{
						ID:       t.ID,
						Type:     attrType,
						Language: t.Language,
						Name:     t.Name,
					})
				}
				continue
			}
		}
		missed = append(missed, estateID)
	}

	if len(missed) == 0 {
		return result, nil
	}

	// 2. Грузим недостающие из БД
	placeholders := []string{}
	args := []interface{}{lang}
	i := 2
	for _, id := range missed {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		args = append(args, id)
		i++
	}

	query := fmt.Sprintf(`
		SELECT are.resident_estate_id, a.type, t.id, t.language, t.name
		FROM attributes_resident_estate are
		JOIN attributes a ON are.attributes_id = a.id
		JOIN translate_attributes t ON t.attributes_id = a.id
		WHERE t.language = $1 AND are.resident_estate_id IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, errors.NewDatabaseError(err, "failed to fetch attributes for multiple estates")
	}
	defer rows.Close()

	// Готовим для кеширования по каждому estateID
	cacheBuffer := make(map[uint64]map[string]attributesModels.AttributeTranslation)

	for rows.Next() {
		var estateID uint64
		var attrType string
		var id int
		var lang, name string

		if err := rows.Scan(&estateID, &attrType, &id, &lang, &name); err != nil {
			continue
		}

		translated := attributesModels.AttributeTranslationWithType{
			ID:       &id,
			Type:     attrType,
			Language: lang,
			Name:     name,
		}
		result[estateID] = append(result[estateID], translated)

		if _, ok := cacheBuffer[estateID]; !ok {
			cacheBuffer[estateID] = make(map[string]attributesModels.AttributeTranslation)
		}
		cacheBuffer[estateID][attrType] = attributesModels.AttributeTranslation{
			ID:       &id,
			Language: lang,
			Name:     name,
		}
	}

	// 3. Сохраняем недостающие в кэш
	for estateID, translations := range cacheBuffer {
		cacheKey := fmt.Sprintf("estate:attributes:%d:lang:%s", estateID, lang)
		if data, err := json.Marshal(translations); err == nil {
			_ = r.redis.Set(ctx, cacheKey, data, time.Hour*24*30).Err()
		}
	}

	return result, nil
}
