package filterService

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	filterDomainRepository "github.com/SoySergo/backend/internal/modules/filter/domain/repository"
	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	"go.uber.org/zap"
)

type FilterGeomService struct {
	filterGeomRepo filterDomainRepository.FilterGeometryRepository
	logger         *zap.Logger
}

func NewFilterGeometry(filterGeomRepo filterDomainRepository.FilterGeometryRepository,
	logger *zap.Logger) filterDomainService.FilterGeometryService {
	return &FilterGeomService{filterGeomRepo: filterGeomRepo, logger: logger}
}

func (s *FilterGeomService) CreateFilterGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error) {

	createdGeometry, err := s.filterGeomRepo.CreateGeometry(ctx, geometry)
	if err != nil {
		return nil, err
	}

	return createdGeometry, nil
}
func (s *FilterGeomService) CreateRawGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error) {
	return s.filterGeomRepo.CreateRawGeometry(ctx, geometry)
}

func (s *FilterGeomService) GetFilterGeometries(ctx context.Context, filterID int) ([]filterDomain.FilterGeometry, error) {
	geometries, err := s.filterGeomRepo.GetGeometriesByFilterID(ctx, filterID)
	if err != nil {
		s.logger.Error("Failed to get filter geometries", zap.Error(err), zap.Int("filter_id", filterID))
		return nil, err
	}

	return geometries, nil
}

func (s *FilterGeomService) GetGeometryByID(ctx context.Context, id int64) (*filterDomain.FilterGeometry, error) {
	geometry, err := s.filterGeomRepo.GetByID(ctx, id, false)
	if err != nil {
		return nil, err
	}

	return geometry, nil
}

func (s *FilterGeomService) GetGeometriesByIDs(ctx context.Context, ids []int64, raw bool) ([]filterDomain.FilterGeometry, error) {
	return s.filterGeomRepo.GetByIDs(ctx, ids, raw)
}

func (s *FilterGeomService) GetRawGeometryByID(ctx context.Context, id int64) (*filterDomain.FilterGeometry, error) {
	return s.filterGeomRepo.GetByID(ctx, id, true)
}

func (s *FilterGeomService) DeleteFilterGeometry(ctx context.Context, geometryID uint64) error {
	err := s.filterGeomRepo.DeleteGeometry(ctx, geometryID)
	if err != nil {
		s.logger.Error("Failed to delete filter geometry", zap.Error(err), zap.Uint64("geometry_id", geometryID))
		return err
	}

	return nil
}

func (s *FilterGeomService) DeleteNoUsed(ctx context.Context) (int64, error) {
	return s.filterGeomRepo.DeleteNoUsedRawGeometry(ctx)
}
