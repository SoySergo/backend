package category

import (
	"context"

	categoryDomain "github.com/SoySergo/backend/internal/modules/category/domain"
	category "github.com/SoySergo/backend/internal/modules/category/repository"
	"go.uber.org/zap"
)

type CategoryService interface {
	GetAllTranslations(ctx context.Context, categoryID int) (map[string]string, error)
	GetTranslation(ctx context.Context, categotyID int, lang string) (*categoryDomain.CategoryTranslation, error)
	GetHouseTypeAllTranslations(ctx context.Context, houseID int) ([]categoryDomain.TranslateHouseType, error)
}

type CategoryServ struct {
	repo   category.Repository
	logger *zap.Logger
}

func NewCategoryService(repo category.Repository, logger *zap.Logger) CategoryService {
	return &CategoryServ{repo: repo, logger: logger}
}

func (s *CategoryServ) GetAllTranslations(ctx context.Context, categoryID int) (map[string]string, error) {

	return s.repo.GetAllTranslations(ctx, categoryID)
}

func (s *CategoryServ) GetTranslation(ctx context.Context, categotyID int, lang string) (*categoryDomain.CategoryTranslation, error) {
	categories, err := s.repo.GetAllTranslations(ctx, categotyID)
	if err != nil {
		return nil, err
	}

	return &categoryDomain.CategoryTranslation{
		ID:       categotyID,
		Language: lang,
		Name:     categories[lang],
	}, nil

}

func (s *CategoryServ) GetHouseTypeAllTranslations(ctx context.Context, houseID int) ([]categoryDomain.TranslateHouseType, error) {
	return s.repo.GetHouseTypeAllTranslations(ctx, houseID)
}
