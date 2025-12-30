package mediaDomainRepository

import (
	"context"

	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
)

type MediaRepository interface {
	GetAllMediasResidentEstateListing(ctx context.Context, estateIDs []uint64) (map[uint64]mediaDomain.AllMedia, error)
}
