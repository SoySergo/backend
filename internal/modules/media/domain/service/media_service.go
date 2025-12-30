package mediaDomainService

import (
	"context"

	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
)

type MediaService interface {
	GetAllMediasResidentEstateListing(ctx context.Context, estateIDs []uint64) (map[uint64]mediaDomain.AllMedia, error)
	GetAllMediasResidentEstate(ctx context.Context, estateIDs uint64) (*mediaDomain.AllMedia, error)
}
