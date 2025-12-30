package filterDomainService

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
)

type FilterGeometryService interface {
	CreateFilterGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error)
	CreateRawGeometry(ctx context.Context, geometry *filterDomain.FilterGeometry) (*filterDomain.FilterGeometry, error)
	GetFilterGeometries(ctx context.Context, filterID int) ([]filterDomain.FilterGeometry, error)
	DeleteFilterGeometry(ctx context.Context, geometryID uint64) error
	GetGeometryByID(ctx context.Context, id int64) (*filterDomain.FilterGeometry, error)
	GetRawGeometryByID(ctx context.Context, id int64) (*filterDomain.FilterGeometry, error)
	GetGeometriesByIDs(ctx context.Context, ids []int64, raw bool) ([]filterDomain.FilterGeometry, error)
	DeleteNoUsed(ctx context.Context) (int64, error)
}
