package attributes

import (
	"context"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/modules/attributes/domain"
	"github.com/SoySergo/backend/internal/modules/attributes/repository"
	"go.uber.org/zap"
)

type Service interface {
	GetOrCreateBatch(ctx context.Context, names []string) ([]int, error)
}

type attrService struct {
	repo   repository.Repository
	logger *zap.Logger
	// translate
}

func NewService(repo repository.Repository, logger *zap.Logger) Service {
	return &attrService{repo, logger}
}

func (s *attrService) GetOrCreateBatch(ctx context.Context, names []string) ([]int, error) {

	foundOrNotFound, err := s.repo.GetIdsByNames(ctx, names)
	if err != nil {
		// Если произошла ошибка в репозитории, логируем ошибку и возвращаем её в сервис
		s.logger.Error("failed to get attributes by names",
			zap.Error(err),
			zap.String("operation", "GetOrCreateBatch"))

		// Можно вернуть кастомную ошибку или внутреннюю ошибку с описанием
		return nil, errors.NewInternalError(err, "failed to get attributes from the repository")
	}

	// Не найденные атрибуты
	notFound := foundOrNotFound.NotFound
	// Найденные атрибуты
	found := foundOrNotFound.Found

	var sAttr []domain.Attribute
	if len(notFound) > 0 {

		var attrStrings []string

		for _, v := range notFound {
			attrStrings = append(attrStrings, v.Name)
		}

		sAttr, err = s.repo.InsertAttributes(ctx, attrStrings)
		if err != nil {
			s.logger.Error("Error save not found attributes", zap.Error(err))
		}

		// Выполнить перевод и сохранение переводов в фоне
		go func(attrCopy []domain.Attribute) {
			// Создаём новый контекст без привязки к основному, чтобы не зависеть от исходного ctx
			bgCtx := context.Background()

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

	var ids []int

	if len(found) > 0 {
		for _, v := range found {
			ids = append(ids, v.ID)
		}
	}
	if len(sAttr) > 0 {
		for _, v := range sAttr {
			ids = append(ids, v.ID)
		}
	}

	return ids, nil

}
