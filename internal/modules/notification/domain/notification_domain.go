package notificationDomain

type BroadcastParams struct {
	Channels    []string    `json:"channels"`
	Data        interface{} `json:"data"`
	SkipHistory bool        `json:"skip_history"`
}

type MessagePayload struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Data        interface{} `json:"data"`
}

// NotificationType представляет тип уведомления
type NotificationType string

const (
	NotificationTypePropertyAdded   NotificationType = "property_added"
	NotificationTypePropertyUpdated NotificationType = "property_updated"
	NotificationTypePriceChanged    NotificationType = "price_changed"
)

// DeliveryTiming представляет тип времени доставки
type DeliveryTiming string

const (
	DeliveryTimingImmediate DeliveryTiming = "immediate"
	DeliveryTimingScheduled DeliveryTiming = "scheduled"
	DeliveryTimingBatched   DeliveryTiming = "batched"
)

// DeliveryMethod представляет метод доставки
type DeliveryMethod string

const (
	DeliveryMethodWS       DeliveryMethod = "websocket"
	DeliveryMethodTelegram DeliveryMethod = "telegram"
	DeliveryMethodBoth     DeliveryMethod = "both"
)

// NotificationStatus представляет статус уведомления
type NotificationStatus string

const (
	NotificationStatusPending    NotificationStatus = "pending"
	NotificationStatusProcessing NotificationStatus = "processing"
	NotificationStatusSent       NotificationStatus = "sent"
	NotificationStatusFailed     NotificationStatus = "failed"
	NotificationStatusCancelled  NotificationStatus = "cancelled"
)

// NotificationPayload представляет полезную нагрузку уведомления
type NotificationPayload struct {
	ObjectID   *uint64                `json:"object_id,omitempty"`   // ID основного объекта
	ObjectIDs  []uint64               `json:"object_ids,omitempty"`  // Множественные ID
	ObjectType string                 `json:"object_type,omitempty"` // Тип объекта (property, user, etc)
	Data       map[string]interface{} `json:"data,omitempty"`        // Дополнительные данные
}
