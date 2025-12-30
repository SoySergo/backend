package location

import (
	"context"

	locationModels "github.com/SoySergo/backend/internal/modules/location/domain/models"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	"go.uber.org/zap"
)

func (s *LocationServ) AdministrativeAllTranslations(ctx context.Context, adminID int) ([]translator.TranslationField, error) {
	return s.Repository.AdministrativeAllTranslations(ctx, adminID)
}

func (s *LocationServ) AdministrativeBatchTranslations(
	ctx context.Context,
	adminIDs map[int]string,
) (map[utils.TranslateMapKey]string, error) {
	return s.Repository.AdministrativeBatchTranslations(ctx, adminIDs)
}

func (s *LocationServ) GetShortLocationAllTranslations(ctx context.Context, input locationModels.InputShortAdmins) (*locationModels.OutputShortAdmins, error) {
	var result locationModels.OutputShortAdmins

	province, err := s.Repository.AdministrativeAllTranslations(ctx, input.ProvinceID)
	if err != nil {
		return nil, err
	}
	result.Province = province

	city, err := s.Repository.AdministrativeAllTranslations(ctx, input.CityID)
	if err != nil {
		return nil, err
	}
	result.City = city

	if input.District != nil {
		district, err := s.Repository.GetAdministrative(ctx, *input.District)
		if err != nil {
			s.logger.Error("Error getting administrative", zap.Error(err))
		}
		result.District = &district
	}
	if input.Neighborhood != nil {
		neighborhood, err := s.Repository.GetAdministrative(ctx, *input.Neighborhood)
		if err != nil {
			s.logger.Error("Error getting administrative", zap.Error(err))
		}
		result.Neighborhood = &neighborhood
	}

	return &result, nil

}
