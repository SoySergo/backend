package markersModule

import (
	"context"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	markerHttpHandler "github.com/SoySergo/backend/internal/modules/markers/handler/http"
	markerRepository "github.com/SoySergo/backend/internal/modules/markers/repository"
	markerService "github.com/SoySergo/backend/internal/modules/markers/service"
	markerWorker "github.com/SoySergo/backend/internal/modules/markers/worker"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type MarkerModule struct {
	service *markerService.MarkerService
	handler *markerHttpHandler.MarkerHandler
	worker  *markerWorker.MarkerWorker
	logger  *zap.Logger
}

// NewModule создает новый модуль маркеров
func NewModule(db *database.PostgresDB, logger *zap.Logger) *MarkerModule {
	// Инициализируем слои
	repo := markerRepository.NewMarkerRepository(db, logger)
	markerWorker := markerWorker.NewMarkerWorker(repo, logger)
	svc := markerService.NewMarkerService(repo, markerWorker, logger)
	handler := markerHttpHandler.NewMarkerHandler(svc, logger)

	return &MarkerModule{
		service: svc,
		handler: handler,
		worker:  markerWorker,
		logger:  logger,
	}
}

// Start запускает модуль
func (m *MarkerModule) Start(ctx context.Context) {
	m.worker.Start(ctx)
	m.logger.Info("markers module started")
}

// Stop останавливает модуль
func (m *MarkerModule) Stop() {
	m.logger.Info("markers module stopped")
	m.worker.Stop()
}

// RegisterRoutes регистрирует роуты модуля
func (m *MarkerModule) RegisterRoutes(api fiber.Router, authMiddleware *middlewares.AuthMiddleware) {
	m.logger.Debug("markersModule : Register Routes")
	m.handler.RegisterRoutes(api, authMiddleware)
}

// GetHandler возвращает HTTP хендлер (для тестирования)
func (m *MarkerModule) GetHandler() *markerHttpHandler.MarkerHandler {
	return m.handler
}

// GetWorker возвращает воркер (для мониторинга)
func (m *MarkerModule) GetWorker() *markerWorker.MarkerWorker {
	return m.worker
}

// GetService возвращает воркер (для мониторинга)
func (m *MarkerModule) GetService() *markerService.MarkerService {
	return m.service
}
