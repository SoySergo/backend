package attributes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/config"
	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"go.uber.org/zap"
)

// TranslateBatchAttributes переводит атрибуты на все языки, сконфигурированные в переводчике
func (r *pgRepo) TranslateBatchAttributes(ctx context.Context, attributes *[]attributesModels.Attribute) (
	[]attributesModels.AttributeCreateTranslations,
	error,
) {
	// Проверяем, что есть атрибуты для перевода
	if attributes == nil || len(*attributes) == 0 {
		return []attributesModels.AttributeCreateTranslations{}, nil
	}

	// Извлекаем только имена атрибутов для перевода
	attributeNames := make([]string, len(*attributes))
	for i, attr := range *attributes {
		attributeNames[i] = attr.Name
	}

	r.logger.Debug("TranslateBatchAttributes", zap.Any("Start translate names: ", attributeNames))
	// Переводим все имена атрибутов на все языки
	translationsMap, err := r.translator.TranslateTextsToAllLanguages(ctx, attributeNames)
	if err != nil {
		return nil, errors.NewError(errors.ErrorTypeExternal, err, "ошибка при вызове внешнего API: deepl")
	}

	r.logger.Debug("TranslateBatchAttributes", zap.Int("Finish translate length: ", len(*attributes)))

	// Подготавливаем результат
	result := make([]attributesModels.AttributeCreateTranslations, len(*attributes))

	// Для каждого атрибута создаем структуру с переводами
	for i, attr := range *attributes {
		// Инициализируем структуру результата
		attributeTranslations := attributesModels.AttributeCreateTranslations{
			ParentID:     attr.ID,
			Translations: []attributesModels.AttributeTranslation{},
		}

		// Для каждого языка из результатов перевода
		for lang, multiResult := range translationsMap {
			// Проверяем, что у нас есть результат для текущего атрибута
			if i < len(multiResult.Results) {
				// Добавляем перевод для текущего языка
				translation := attributesModels.AttributeTranslation{
					Language: lang,
					Name:     multiResult.Results[i].Text,
				}
				attributeTranslations.Translations = append(attributeTranslations.Translations, translation)
			}
		}

		// Добавляем структуру с переводами в результат
		result[i] = attributeTranslations
	}

	return result, nil
}

func (r *pgRepo) GetTranslationsWithIDs(ctx context.Context, ids map[int]struct{}, lang *string) (map[utils.TranslateMapKey]string, error) {
	start := time.Now()
	operation := "Attributes.GetTranslationsWithIDs"
	r.logger.Debug("GetTranslationsWithIDs", zap.String("Start operation", operation))
	result := make(map[utils.TranslateMapKey]string)

	cacheKeys := make([]string, 0, len(ids))
	cacheKeyToAttrID := make(map[string]int)
	languages := make(map[string]struct{})

	// Подготовка cacheKeys
	if lang != nil {
		for id := range ids {
			cacheKey := fmt.Sprintf("attribute:%d:lang:%s", id, *lang)
			cacheKeys = append(cacheKeys, cacheKey)
			cacheKeyToAttrID[cacheKey] = id
			languages[*lang] = struct{}{}
		}
	} else {
		for id := range ids {
			for _, l := range config.Languages {
				cacheKey := fmt.Sprintf("attribute:%d:lang:%s", id, l)
				cacheKeys = append(cacheKeys, cacheKey)
				cacheKeyToAttrID[cacheKey] = id
				languages[l] = struct{}{}
			}
		}
	}

	// 2. MGET из Redis
	cachedResults, err := r.redis.MGet(ctx, cacheKeys...).Result()
	if err != nil {
		r.logger.Warn("Redis MGET failed", zap.Error(err))
	}

	r.logger.Debug("GetTranslationsWithIDs", zap.Any("cachedReuslts", len(cachedResults)))
	missingAttrIDs := make(map[int]struct{})
	for i, raw := range cachedResults {
		cacheKey := cacheKeys[i]
		attrID := cacheKeyToAttrID[cacheKey]

		if raw == nil {
			missingAttrIDs[attrID] = struct{}{}
			continue
		}
		var fields []translator.TranslationField
		if err := json.Unmarshal([]byte(raw.(string)), &fields); err != nil {
			r.logger.Warn("cache unmarshal failed", zap.Int("attribute_id", attrID), zap.Error(err))
			missingAttrIDs[attrID] = struct{}{}
			continue
		}
		for _, f := range fields {
			result[utils.TranslateMapKey{ID: f.ID, Language: f.Language}] = f.Name
		}
	}

	// 3. Запрос в БД
	if len(missingAttrIDs) > 0 {
		r.logger.Debug("AttributesBatchTranslations", zap.Int("missed_translations", len(missingAttrIDs)))

		attrIDList := make([]int, 0, len(missingAttrIDs))
		for id := range missingAttrIDs {
			attrIDList = append(attrIDList, id)
		}

		langList := make([]string, 0, len(languages))
		for l := range languages {
			langList = append(langList, l)
		}

		query := `
			SELECT attributes_id, language, name
			FROM translate_attributes
			WHERE attributes_id = ANY($1) AND language = ANY($2)
		`
		rows, err := r.db.Pool.Query(ctx, query, attrIDList, langList)
		if err != nil {
			r.logger.Error("DB query failed", zap.Error(err), zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(err, "failed to fetch batch translations")
		}
		defer rows.Close()

		cacheBuffer := make(map[string][]translator.TranslationField) // key -> fields

		for rows.Next() {
			var attrID int
			var lang, name string
			if err := rows.Scan(&attrID, &lang, &name); err != nil {
				r.logger.Warn("row scan failed", zap.Error(err))
				continue
			}
			result[utils.TranslateMapKey{ID: attrID, Language: lang}] = name
			cacheKey := fmt.Sprintf("attribute:%d:lang:%s", attrID, lang)
			cacheBuffer[cacheKey] = append(cacheBuffer[cacheKey], translator.TranslationField{
				ID:       attrID,
				Language: lang,
				Name:     name,
			})
		}

		if err := rows.Err(); err != nil {
			r.logger.Error("row iteration error", zap.Error(err))
			return nil, errors.NewDatabaseError(err, "row iteration failed")
		}

		// 4. Пакетное сохранение в Redis через MSET
		cacheData := make([]interface{}, 0, len(cacheBuffer)*2)
		for cacheKey, fields := range cacheBuffer {
			marshaled, err := json.Marshal(fields)
			if err != nil {
				r.logger.Warn("marshal error", zap.String("cache_key", cacheKey), zap.Error(err))
				continue
			}
			cacheData = append(cacheData, cacheKey, marshaled)
		}

		if len(cacheData) > 0 {
			if err := r.redis.MSet(ctx, cacheData...).Err(); err != nil {
				r.logger.Warn("failed to batch update redis cache", zap.Error(err))
			}

			// Установка TTL отдельно (Redis MSET не поддерживает TTL)
			for i := 0; i < len(cacheData); i += 2 {
				cacheKey := cacheData[i].(string)
				if err := r.redis.Expire(ctx, cacheKey, time.Hour*24*30).Err(); err != nil {
					r.logger.Warn("failed to set TTL", zap.String("key", cacheKey), zap.Error(err))
				}
			}
		}
		r.logger.Debug("AttributesBatchTranslations", zap.Int("cacheData length", len(cacheData)))
	}

	metrics.ObserveDBQuery("attributes.GetTranslationsWithIDs", time.Since(start), nil)

	r.logger.Debug("AttributesBatchTranslations", zap.Any("Result: ", len(result)))

	return result, nil
}
