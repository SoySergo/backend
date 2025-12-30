package notificationModels

import (
	"time"

	notificationDomain "github.com/SoySergo/backend/internal/modules/notification/domain"
	"github.com/google/uuid"
)

// NotificationTemplate представляет шаблон уведомления
type NotificationTemplate struct {
	ID            uuid.UUID                           `json:"id" db:"id"`
	Type          notificationDomain.NotificationType `json:"type" db:"type"`
	TitleTemplate string                              `json:"title_template" db:"title_template"`
	BodyTemplate  string                              `json:"body_template" db:"body_template"`
	CreatedAt     time.Time                           `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time                           `json:"updated_at" db:"updated_at"`
}

// UserNotificationSettings представляет настройки уведомлений пользователя
type UserNotificationSettings struct {
	ID               uuid.UUID                           `json:"id" db:"id"`
	UserID           int                                 `json:"user_id" db:"user_id"`
	NotificationType notificationDomain.NotificationType `json:"notification_type" db:"notification_type"`
	WSEnabled        bool                                `json:"ws_enabled" db:"ws_enabled"`
	TelegramEnabled  bool                                `json:"telegram_enabled" db:"telegram_enabled"`
	DeliveryTiming   notificationDomain.DeliveryTiming   `json:"delivery_timing" db:"delivery_timing"`
	BatchInterval    *time.Duration                      `json:"batch_interval" db:"batch_interval"`   // для batched
	ScheduledTimes   []string                            `json:"scheduled_times" db:"scheduled_times"` // для scheduled, формат "15:04"
	Timezone         string                              `json:"timezone" db:"timezone"`
	CreatedAt        time.Time                           `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time                           `json:"updated_at" db:"updated_at"`
}

// Notification представляет уведомление
type Notification struct {
	ID             uuid.UUID                              `json:"id" db:"id"`
	UserID         int                                    `json:"user_id" db:"user_id"`
	Type           notificationDomain.NotificationType    `json:"type" db:"type"`
	Title          string                                 `json:"title" db:"title"`
	Body           string                                 `json:"body" db:"body"`
	Status         notificationDomain.NotificationStatus  `json:"status" db:"status"`
	DeliveryMethod notificationDomain.DeliveryMethod      `json:"delivery_method" db:"delivery_method"`
	Payload        notificationDomain.NotificationPayload `json:"payload" db:"payload"`   // jsonb в БД
	Metadata       map[string]string                      `json:"metadata" db:"metadata"` // jsonb в БД
	SentAt         *time.Time                             `json:"sent_at" db:"sent_at"`
	CreatedAt      time.Time                              `json:"created_at" db:"created_at"`
}

// UserTelegramConnection представляет подключение пользователя к Telegram
type UserTelegramConnection struct {
	ID             uuid.UUID `json:"id" db:"id"`
	UserID         int       `json:"user_id" db:"user_id"`
	TelegramChatID int64     `json:"telegram_chat_id" db:"telegram_chat_id"`
	IsActive       bool      `json:"is_active" db:"is_active"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// NotificationRequest представляет запрос на отправку уведомления
type NotificationRequest struct {
	UserID           int                                    `json:"user_id"`
	NotificationType notificationDomain.NotificationType    `json:"notification_type"`
	Data             map[string]interface{}                 `json:"data"`
	Payload          notificationDomain.NotificationPayload `json:"payload"`
	ScheduledFor     *time.Time                             `json:"scheduled_for,omitempty"`
}

// UserOnlineStatus представляет статус пользователя онлайн

// NotificationFilter представляет фильтр для получения уведомлений
type NotificationFilter struct {
	UserID   int                                     `json:"user_id"`
	Types    []notificationDomain.NotificationType   `json:"types,omitempty"`
	Status   []notificationDomain.NotificationStatus `json:"status,omitempty"`
	DateFrom *time.Time                              `json:"date_from,omitempty"`
	DateTo   *time.Time                              `json:"date_to,omitempty"`
	Limit    int                                     `json:"limit"`
	Offset   int                                     `json:"offset"`
}

// NotificationHistory представляет историю уведомлений пользователя
type NotificationHistory struct {
	Notifications []Notification `json:"notifications"`
	Total         int64          `json:"total"`
	HasMore       bool           `json:"has_more"`
}
