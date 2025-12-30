package filterDomainRepository

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
)

type FilterGeometryRepository interface {
	CreateGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error)
	CreateRawGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error)
	DeleteGeometry(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id int64, raw bool) (*filterDomain.FilterGeometry, error)
	GetByIDs(ctx context.Context, ids []int64, raw bool) ([]filterDomain.FilterGeometry, error)
	GetGeometriesByFilterID(ctx context.Context, filterID int) ([]filterDomain.FilterGeometry, error)
	UpdateGeometry(ctx context.Context, geometry *filterDomain.UpdateFilterGeometry) (*filterDomain.FilterGeometry, error)
	UpdateBatchGeometry(ctx context.Context, geometries []filterDomain.UpdateFilterGeometry) ([]filterDomain.FilterGeometry, error)
	CreateBatchGeometry(ctx context.Context, geometries []filterDomain.FilterGeometry) ([]filterDomain.FilterGeometry, error)
	DeleteNoUsedRawGeometry(ctx context.Context) (int64, error)
}
