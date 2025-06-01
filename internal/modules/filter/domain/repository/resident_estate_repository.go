package filterDomainRepository

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
)

type FiltersResidentEstateRepository interface {
	Create(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error)
	Update(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error)
	UpdateBuilder(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error)
	Delete(ctx context.Context, filterID int64, userID int) error
	GetListByUserID(ctx context.Context, userID int) ([]filterDomain.ResidentEstateFiltersFool, error)
	GetByID(ctx context.Context, userID int, filterID int64) (*filterDomain.ResidentEstateFiltersFool, error)
	GetLastUsed(ctx context.Context, userID int) (*filterDomain.ResidentEstateFiltersFool, error)
	LastUse(ctx context.Context, userID int, filterID int64) error
}
