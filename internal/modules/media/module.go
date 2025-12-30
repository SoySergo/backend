package mediaModule

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	mediaDomainService "github.com/SoySergo/backend/internal/modules/media/domain/service"
	mediaHttpHandler "github.com/SoySergo/backend/internal/modules/media/handler/http"
	mediaRepository "github.com/SoySergo/backend/internal/modules/media/repository"
	mediaService "github.com/SoySergo/backend/internal/modules/media/service"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type MediaModule struct {
	service mediaDomainService.MediaService
	handler *mediaHttpHandler.MediaHandler
	logger  *zap.Logger
}

// NewModule создает новый модуль медиа
func NewModule(db *database.PostgresDB, redis *redis.Client, logger *zap.Logger) *MediaModule {
	// Инициализируем слои
	repo := mediaRepository.NewMediaRepository(db, redis, logger)
	svc := mediaService.NewMediaService(repo, logger)
	handler := mediaHttpHandler.NewMediaHandler(&svc, logger)

	return &MediaModule{
		handler: handler,
		service: svc,
		logger:  logger,
	}
}

// Start запускает модуль
func (m *MediaModule) Start(ctx context.Context) {
	m.logger.Info("MediaModule: started")
}

// Stop останавливает модуль
func (m *MediaModule) Stop() {

	m.logger.Info("MediaModule: stopped")
}

// RegisterRoutes регистрирует роуты модуля
func (m *MediaModule) RegisterRoutes(api fiber.Router, authMiddleware *middlewares.AuthMiddleware) {
	m.logger.Debug("MediaModule : Register Routes")
	// m.handler.RegisterRoutes(api, authMiddleware)
}

func (m *MediaModule) GetMediaService() mediaDomainService.MediaService {
	return m.service
}
