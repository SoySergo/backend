package autoSearchService

import (
	"context"

	autoSearchDomainDTO "github.com/SoySergo/backend/internal/modules/autosearch/domain/dto"
	autoSearchDomainRepository "github.com/SoySergo/backend/internal/modules/autosearch/domain/repository"
	autoSearchDomainService "github.com/SoySergo/backend/internal/modules/autosearch/domain/service"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	residentEstateDomainService "github.com/SoySergo/backend/internal/modules/resident_estate/domain/service"
	"go.uber.org/zap"
)

type AutoSearchService struct {
	logger            *zap.Logger
	repository        autoSearchDomainRepository.AutoSearchRepository
	residentEstateSvc residentEstateDomainService.ResidentEstateService
}

func NewAutoSearchService(
	logger *zap.Logger,
	repository autoSearchDomainRepository.AutoSearchRepository,
	residentEstateSvc residentEstateDomainService.ResidentEstateService,
) autoSearchDomainService.AutoSearchService {
	return &AutoSearchService{
		logger:            logger,
		repository:        repository,
		residentEstateSvc: residentEstateSvc,
	}
}

func (s *AutoSearchService) AutoSearchListing(
	ctx context.Context,
	query autoSearchDomainDTO.AutoSearchQueryParams,
	userID int,
) (residentEstateModels.ListingResponse, error) {

	s.logger.Debug("Start GetPropertyIDs")
	// Получить ids объектов
	ids, err := s.repository.GetPropertyIDs(ctx, query, userID)
	if err != nil {
		return residentEstateModels.ListingResponse{}, err
	}

	s.logger.Debug("Start GetListByIds")

	result, err := s.residentEstateSvc.GetListByIds(ctx, query.Page, query.Lang, ids)
	if err != nil {
		return residentEstateModels.ListingResponse{}, nil
	}

	return result, nil

}

// func (s *AutoSearchService) UserPropertyIDsFromList(
// 	ctx context.Context,
// 	query autoSearchDomainDTO.AutoSearchQueryParams,
// 	userID int) ([]uint64, error) {

// 	return s.repository.GetPropertyIDs(ctx, query, userID)
// }
