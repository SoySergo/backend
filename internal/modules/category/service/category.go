package category

import (
	"context"

	category "github.com/SoySergo/backend/internal/modules/category/repository"
	"github.com/SoySergo/backend/internal/translator"
	"go.uber.org/zap"
)

type CategoryService interface {
	GetAllTranslations(ctx context.Context, categoryID int) (*[]translator.TranslationField, error)
}

type CategoryServ struct {
	repo   category.Repository
	logger *zap.Logger
}

func NewCategoryService(repo category.Repository, logger *zap.Logger) CategoryService {
	return &CategoryServ{repo: repo, logger: logger}
}

func (s *CategoryServ) GetAllTranslations(ctx context.Context, categoryID int) (*[]translator.TranslationField, error) {
	return s.repo.GetAllTranslations(ctx, categoryID)
}
