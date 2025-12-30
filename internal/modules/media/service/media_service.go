package mediaService

import (
	"context"

	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
	mediaDomainRepository "github.com/SoySergo/backend/internal/modules/media/domain/repository"
	mediaDomainService "github.com/SoySergo/backend/internal/modules/media/domain/service"
	"go.uber.org/zap"
)

type MediaServ struct {
	repo   mediaDomainRepository.MediaRepository
	logger *zap.Logger
}

func NewMediaService(repo mediaDomainRepository.MediaRepository, logger *zap.Logger) mediaDomainService.MediaService {
	return &MediaServ{repo: repo, logger: logger}
}

func (s *MediaServ) GetAllMediasResidentEstateListing(ctx context.Context, estateIDs []uint64) (map[uint64]mediaDomain.AllMedia, error) {
	s.logger.Debug("use media repo")
	return s.repo.GetAllMediasResidentEstateListing(ctx, estateIDs)
}
func (s *MediaServ) GetAllMediasResidentEstate(ctx context.Context, estateID uint64) (*mediaDomain.AllMedia, error) {
	medias, err := s.repo.GetAllMediasResidentEstateListing(ctx, []uint64{estateID})
	if err != nil || len(medias) == 0 {
		return nil, err
	}
	media := medias[estateID]

	return &media, nil

}
