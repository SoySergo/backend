package filterDomainRepository

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
)

type FiltersResidentEstateRepository interface {
	Create(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error)
	Update(ctx context.Context, filters *filterDomain.ResidentEstateFilter) (*filterDomain.ResidentEstateFilter, error)
	Delete(ctx context.Context, filterID int, userID int) error
	GetListByUserID(ctx context.Context, userID int) ([]filterDomain.ResidentEstateFilter, error)
	GetByID(ctx context.Context, userID, filterID int) (*filterDomain.ResidentEstateFilter, error)
	GetLastUsed(ctx context.Context, userID int) (*filterDomain.ResidentEstateFilter, error)
	LastUse(ctx context.Context, userID, filterID int) error
}
