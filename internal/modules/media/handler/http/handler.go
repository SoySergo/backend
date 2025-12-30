package mediaHttpHandler

import (
	mediaDomainService "github.com/SoySergo/backend/internal/modules/media/domain/service"
	"go.uber.org/zap"
)

type MediaHandler struct {
	service *mediaDomainService.MediaService
	logger  *zap.Logger
}

func NewMediaHandler(
	service *mediaDomainService.MediaService,
	logger *zap.Logger) *MediaHandler {
	return &MediaHandler{
		service: service,
		logger:  logger,
	}
}
