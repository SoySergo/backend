package notificationService

import (
	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	// notificationDomainRepository "github.com/SoySergo/backend/internal/modules/notification/domain/repository"
	notificationDomain "github.com/SoySergo/backend/internal/modules/notification/domain"
	notificationRepository "github.com/SoySergo/backend/internal/modules/notification/repository"
	notificationWorker "github.com/SoySergo/backend/internal/modules/notification/worker"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"go.uber.org/zap"
)

type NotificationSvc struct {
	logger *zap.Logger
	repo   notificationRepository.NotificationRepository
	worker *notificationWorker.NotificationWorker
}

type NotificationService interface {
	SendToUsers(
		estate *residentEstateModels.ResidentEstateShort,
		settings []autoSearchDomain.UserSettings,
		title string,
		notificationType notificationDomain.NotificationType)
}

func NewNotificationService(
	logger *zap.Logger,
	repo notificationRepository.NotificationRepository,
	worker *notificationWorker.NotificationWorker,
) NotificationService {
	return &NotificationSvc{
		logger: logger,
		repo:   repo,
		worker: worker,
	}
}

// func (s *NotificationSvc) getActiveAutosearchChannels() ([]string, error) {
// 	return s.repo.GetActiveAutosearchChannels()
// }

// func (s *NotificationSvc) groadcastAutosearchMessage(title, description string, data interface{}) error {
// 	return s.repo.BroadcastAutosearchMessage(title, description, data)
// }

func (s *NotificationSvc) SendToUsers(
	estate *residentEstateModels.ResidentEstateShort,
	settings []autoSearchDomain.UserSettings,
	title string,
	notificationType notificationDomain.NotificationType,
) {
	s.worker.SendToUsers(estate, settings, title, notificationType)
}
