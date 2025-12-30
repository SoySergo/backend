package attributes

import (
	"context"

	"github.com/SoySergo/backend/internal/errors"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	attributes "github.com/SoySergo/backend/internal/modules/attributes/repository"
	"github.com/SoySergo/backend/internal/utils"

	"go.uber.org/zap"
)

type AttributesService interface {
	GetOrCreateBatch(ctx context.Context, names []attributesModels.AttributeTypeName) ([]attributesModels.Attribute, error)
	MapIdsAttributesProcessing(
		ctx context.Context,
		attributes map[attributesModels.AttributeTypeName][]uint64) (
		map[uint64][]int, error,
	)
	GetTranslationsWithIDs(ctx context.Context, ids map[int]struct{}, lang *string) (map[utils.TranslateMapKey]string, error)
	GetAttributesForEstate(ctx context.Context, estateID uint64, lang string) ([]attributesModels.AttributeTranslationWithType, error)
}

type attrService struct {
	repo   attributes.Repository
	logger *zap.Logger
	// translate
}

func NewAttributesService(repo attributes.Repository, logger *zap.Logger) AttributesService {
	return &attrService{repo, logger}
}

func (s *attrService) GetOrCreateBatch(ctx context.Context, attrs []attributesModels.AttributeTypeName) ([]attributesModels.Attribute, error) {

	foundOrNotFound, err := s.repo.GetIdsTypeName(ctx, attrs)
	if err != nil {
		// Если произошла ошибка в репозитории, логируем ошибку и возвращаем её в сервис
		s.logger.Error("failed to get attributes by names",
			zap.Error(err),
			zap.String("operation", "GetOrCreateBatch"))

		return nil, errors.NewInternalError(err, "failed to get attributes from the repository")
	}

	// Не найденные атрибуты
	notFound := foundOrNotFound.NotFound
	// Найденные атрибуты
	found := foundOrNotFound.Found
	s.logger.Debug("Get or create batch:", zap.Int("Found: ", len(found)))
	s.logger.Debug("Get or create batch:", zap.Int("Not found: ", len(notFound)))

	var sAttr []attributesModels.Attribute
	if len(notFound) > 0 {

		var attributes []attributesModels.AttributeTypeName

		for _, v := range notFound {
			a := attributesModels.AttributeTypeName{
				Type: v.Type,
				Name: v.Name,
			}
			attributes = append(attributes, a)
		}

		sAttr, err = s.repo.InsertAttributes(ctx, attributes)
		if err != nil {
			s.logger.Error("Error save not found attributes", zap.Error(err))
		}

		// Выполнить перевод и сохранение переводов в фоне
		go func(attrCopy []attributesModels.Attribute) {
			// Создаём новый контекст без привязки к основному, чтобы не зависеть от исходного ctx
			bgCtx := context.Background()
			s.logger.Debug("Start background translate:", zap.Int("Length: ", len(attrCopy)))

			tAttr, err := s.repo.TranslateBatchAttributes(bgCtx, &attrCopy)
			if err != nil {
				s.logger.Error("Error translate", zap.Error(err))
				return
			}

			err = s.repo.InsertAttributeTranslationsBatch(bgCtx, tAttr)
			if err != nil {
				s.logger.Error("Error save attribute translation", zap.Error(err))
			}
		}(sAttr)
	}

	collection := append(found, sAttr...)
	s.logger.Debug("Get or create batch:", zap.Int("Finish collection length: ", len(collection)))

	return collection, nil

}

func (s *attrService) MapIdsAttributesProcessing(
	ctx context.Context,
	attributes map[attributesModels.AttributeTypeName][]uint64) (
	map[uint64][]int, error,
) {

	// Собирают атрибуты тут, а потом по типу и имени найду в мапе ids объектов и прикреплю
	var attrsTypeName []attributesModels.AttributeTypeName
	for i := range attributes {
		attrsTypeName = append(attrsTypeName, i)
	}
	s.logger.Debug("Collection attributes", zap.Int("Length", len(attrsTypeName)))

	result, err := s.GetOrCreateBatch(ctx, attrsTypeName)
	if err != nil {
		return nil, err
	}

	s.logger.Debug("Start transform attributes", zap.Int("Length", len(result)))
	// Где uint64 id объекта, []int ids атрибутов
	transformedData := make(map[uint64][]int)

	for _, attr := range result {
		attrKey := attributesModels.AttributeTypeName{
			Type: attr.Type,
			Name: attr.Name,
		}

		objectIDs, ok := attributes[attrKey]
		if !ok {
			continue // такого атрибута нет в исходной карте
		}

		for _, objectID := range objectIDs {
			transformedData[objectID] = append(transformedData[objectID], attr.ID)
		}
	}
	s.logger.Debug("Transformed attributes", zap.Int("Length", len(transformedData)))

	return transformedData, nil
}

func (s *attrService) CreateConnectionWithEstate(ctx context.Context, attributes []attributesModels.AttributesConnectionWithEstate) error {
	err := s.repo.InsertConnectionWithEstate(ctx, attributes)
	if err != nil {
		return err
	}

	return nil
}

func (s *attrService) GetTranslationsWithIDs(
	ctx context.Context,
	ids map[int]struct{},
	lang *string) (map[utils.TranslateMapKey]string, error) {

	return s.repo.GetTranslationsWithIDs(ctx, ids, nil)
}

func (s *attrService) GetAttributesForEstate(ctx context.Context, estateID uint64, lang string) ([]attributesModels.AttributeTranslationWithType, error) {
	return s.repo.GetAttributesForEstate(ctx, estateID, lang)
}
