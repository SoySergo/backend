package notificationModule

import (
	"context"

	"github.com/SoySergo/backend/config"
	notificationRepository "github.com/SoySergo/backend/internal/modules/notification/repository"
	notificationService "github.com/SoySergo/backend/internal/modules/notification/service"
	notificationWorker "github.com/SoySergo/backend/internal/modules/notification/worker"
	"go.uber.org/zap"
)

type NotificationModule struct {
	logger       *zap.Logger
	wsRepository notificationRepository.NotificationRepository
	service      notificationService.NotificationService
	worker       *notificationWorker.NotificationWorker
}

// Соединить, потестить и тд
func RegisterNotificationModule(logger *zap.Logger, cfg *config.WSApiConfig) *NotificationModule {

	repo := notificationRepository.NewCentrifugoRepo(
		logger,
		cfg.ApiKey,
		cfg.Endpoint,
	)

	worker := notificationWorker.NewNotificationWorker(logger, repo)
	svc := notificationService.NewNotificationService(logger, repo, worker)

	return &NotificationModule{
		logger:       logger,
		wsRepository: repo,
		service:      svc,
		worker:       worker,
	}

}

func (m *NotificationModule) Start(ctx context.Context) {
	m.worker.Start(ctx)
	m.logger.Info("NotificationModule: started")
}

// Stop завершает работу воркера
func (m *NotificationModule) Stop() {
	m.logger.Info("NotificationModule: stopped")
	m.worker.Stop()
}

// Возвращает сервис
func (m *NotificationModule) GetService() notificationService.NotificationService {
	return m.service
}
