package filterDomainService

import (
	"context"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
)

type FiltersResidentEstateService interface {
	CreateFilter(ctx context.Context, filter *filterDomain.ResidentEstateFiltersFool) (*filterDomain.ResidentEstateFiltersFool, error)
	UpdateFilter(ctx context.Context, filter *filterDomain.ResidentEstateFiltersFool) (*filterDomain.ResidentEstateFiltersFool, error)
	DeleteFilter(ctx context.Context, filterID int64, userID int) error
	GetFiltersByUserID(ctx context.Context, userID int) ([]filterDomain.ResidentEstateFiltersFool, error)
	GetFilterByID(ctx context.Context, userID int, filterID int64) (*filterDomain.ResidentEstateFiltersFool, error)
	GetLastUsedFilter(ctx context.Context, userID int) (*filterDomain.ResidentEstateFiltersFool, error)
	MarkFilterAsUsed(ctx context.Context, userID int, filterID int64) error
}
