package filterService

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	filterDomainRepository "github.com/SoySergo/backend/internal/modules/filter/domain/repository"
	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"

	"go.uber.org/zap"
)

type FilterServ struct {
	filterRepo         filterDomainRepository.FiltersResidentEstateRepository
	filterGeometryRepo filterDomainRepository.FilterGeometryRepository
	logger             *zap.Logger
}

func NewFilterService(
	filterRepo filterDomainRepository.FiltersResidentEstateRepository,
	filterGeometryRepo filterDomainRepository.FilterGeometryRepository,
	logger *zap.Logger,
) filterDomainService.FiltersResidentEstateService {
	return &FilterServ{
		filterRepo:         filterRepo,
		filterGeometryRepo: filterGeometryRepo,
		logger:             logger,
	}
}

func (s *FilterServ) CreateFilter(ctx context.Context, filter *filterDomain.ResidentEstateFiltersFool) (*filterDomain.ResidentEstateFiltersFool, error) {

	// Set default values
	if filter.Lang == "" {
		filter.Lang = "es"
	}
	if filter.Sort == "" {
		filter.Sort = string(filterDomain.SortByDateCreate)
	}
	if filter.SortOrder == "" {
		filter.SortOrder = string(filterDomain.OrderDesc)
	}
	if filter.MarkerType == "" {
		filter.MarkerType = string(filterDomain.MarkerAll)
	}

	createdFilter, err := s.filterRepo.Create(ctx, &filter.ResidentEstateFilter)
	if err != nil {
		return nil, err
	}

	respGeometry, err := s.utilUpdateOrCreateGeometry(ctx, filter.Geometry, createdFilter.ID)
	if err != nil {
		return nil, err
	}

	resp := filterDomain.ResidentEstateFiltersFool{
		ResidentEstateFilter: filter.ResidentEstateFilter,
		Geometry:             respGeometry,
	}

	return &resp, nil
}

func (s *FilterServ) UpdateFilter(ctx context.Context, filter *filterDomain.ResidentEstateFiltersFool) (*filterDomain.ResidentEstateFiltersFool, error) {

	updatedFilter, err := s.filterRepo.UpdateBuilder(ctx, &filter.ResidentEstateFilter)
	// updatedFilter, err := s.filterRepo.Update(ctx, filter)
	if err != nil {
		return nil, err
	}

	respGeometry, err := s.utilUpdateOrCreateGeometry(ctx, filter.Geometry, updatedFilter.ID)
	if err != nil {
		return nil, err
	}

	respFilter := filterDomain.ResidentEstateFiltersFool{
		ResidentEstateFilter: *updatedFilter,
		Geometry:             respGeometry,
	}

	return &respFilter, nil
}

func (s *FilterServ) DeleteFilter(ctx context.Context, filterID int64, userID int) error {
	err := s.filterRepo.Delete(ctx, filterID, userID)
	if err != nil {
		return err
	}

	return nil
}

func (s *FilterServ) GetFiltersByUserID(ctx context.Context, userID int) ([]filterDomain.ResidentEstateFiltersFool, error) {
	filters, err := s.filterRepo.GetListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return filters, nil
}

func (s *FilterServ) GetFilterByID(ctx context.Context, userID int, filterID int64) (*filterDomain.ResidentEstateFiltersFool, error) {
	filter, err := s.filterRepo.GetByID(ctx, userID, filterID)
	if err != nil {
		return nil, err
	}

	return filter, nil
}

func (s *FilterServ) GetLastUsedFilter(ctx context.Context, userID int) (*filterDomain.ResidentEstateFiltersFool, error) {
	filter, err := s.filterRepo.GetLastUsed(ctx, userID)
	if err != nil {
		return nil, err
	}

	return filter, nil
}

func (s *FilterServ) MarkFilterAsUsed(ctx context.Context, userID int, filterID int64) error {
	err := s.filterRepo.LastUse(ctx, userID, filterID)
	if err != nil {
		return err
	}

	return nil
}

func (s *FilterServ) utilUpdateOrCreateGeometry(ctx context.Context, geometry []filterDomain.FilterGeometry, filterID int64) ([]filterDomain.FilterGeometry, error) {
	var saveGeometries []filterDomain.FilterGeometry
	var updateGeometries []filterDomain.UpdateFilterGeometry

	for _, geom := range geometry {

		s.logger.Debug("utilUpdateOrCreateGeometry", zap.Any("geomID", geom.ID))
		s.logger.Debug("utilUpdateOrCreateGeometry", zap.Any("geom", geom))
		if geom.ID != 0 {
			g := filterDomain.UpdateFilterGeometry{
				ID:       &geom.ID,
				Geometry: &geom.Geometry,
				FilterID: &filterID,
				LastUsed: geom.LastUsed,
			}
			s.logger.Debug("utilUpdateOrCreate", zap.Any("append", g))
			updateGeometries = append(updateGeometries, g)
		} else {
			saveGeometries = append(saveGeometries, filterDomain.FilterGeometry{
				ID:       geom.ID,
				Geometry: geom.Geometry,
				FilterID: filterID,
				LastUsed: geom.LastUsed,
			})
		}
	}

	var finalGeoms []filterDomain.FilterGeometry

	if len(saveGeometries) > 0 {
		geometry, err := s.filterGeometryRepo.CreateBatchGeometry(ctx, saveGeometries)
		if err != nil {
			s.logger.Error("Failed to create batch geometries", zap.Error(err))
			return nil, err
		}
		finalGeoms = append(finalGeoms, geometry...)
	}

	if len(updateGeometries) > 0 {
		geometry, err := s.filterGeometryRepo.UpdateBatchGeometry(ctx, updateGeometries)
		if err != nil {
			s.logger.Error("Failed to update batch geometries", zap.Error(err))
			return nil, err
		}
		finalGeoms = append(finalGeoms, geometry...)
	}

	return finalGeoms, nil
}
