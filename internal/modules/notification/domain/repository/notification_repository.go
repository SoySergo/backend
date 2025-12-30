package notificationDomainRepository

type NotificationRepository interface {
	GetActiveAutosearchChannels() ([]string, error)
	BroadcastAutosearchMessage(title, description string, data interface{}) error
}
