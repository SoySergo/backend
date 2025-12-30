package notificationDomainService

type NotificationService interface {
	GetActiveAutosearchChannels() ([]string, error)
	BroadcastAutosearchMessage(title, description string, data interface{}) error
}
