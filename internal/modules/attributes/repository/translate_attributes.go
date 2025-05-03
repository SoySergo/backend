package repository

import (
	"context"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/modules/attributes/domain"
)

// TranslateBatchAttributes переводит атрибуты на все языки, сконфигурированные в переводчике
func (r *pgRepo) TranslateBatchAttributes(ctx context.Context, attributes *[]domain.Attribute) (
	[]domain.AttributeCreateTranslations,
	error,
) {
	// Проверяем, что есть атрибуты для перевода
	if attributes == nil || len(*attributes) == 0 {
		return []domain.AttributeCreateTranslations{}, nil
	}

	// Извлекаем только имена атрибутов для перевода
	attributeNames := make([]string, len(*attributes))
	for i, attr := range *attributes {
		attributeNames[i] = attr.Name
	}

	// Переводим все имена атрибутов на все языки
	translationsMap, err := r.translator.TranslateTextsToAllLanguages(ctx, attributeNames)
	if err != nil {
		return nil, errors.NewError(errors.ErrorTypeExternal, err, "ошибка при вызове внешнего API: deepl")
	}

	// Подготавливаем результат
	result := make([]domain.AttributeCreateTranslations, len(*attributes))

	// Для каждого атрибута создаем структуру с переводами
	for i, attr := range *attributes {
		// Инициализируем структуру результата
		attributeTranslations := domain.AttributeCreateTranslations{
			ParentID:     attr.ID,
			Translations: []domain.AttributeTranslation{},
		}

		// Для каждого языка из результатов перевода
		for lang, multiResult := range translationsMap {
			// Проверяем, что у нас есть результат для текущего атрибута
			if i < len(multiResult.Results) {
				// Добавляем перевод для текущего языка
				translation := domain.AttributeTranslation{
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
