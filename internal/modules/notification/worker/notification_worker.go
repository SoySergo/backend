package notificationWorker

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	notificationDomain "github.com/SoySergo/backend/internal/modules/notification/domain"
	notificationRepository "github.com/SoySergo/backend/internal/modules/notification/repository"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"go.uber.org/zap"
)

type NotificationWorker struct {
	logger                *zap.Logger
	cRepo                 notificationRepository.NotificationRepository
	client                *http.Client
	activeAutoSearchUsers map[string]struct{}
	autoSearchWait        bool

	sendChan chan preparePayload
	stopChan chan struct{}
	wg       sync.WaitGroup
	mu       sync.RWMutex
}

type preparePayload struct {
	Type     notificationDomain.NotificationType
	Title    string
	Estate   *residentEstateModels.ResidentEstateShort
	Settings []autoSearchDomain.UserSettings
}
type sendPayload struct {
	Type   notificationDomain.NotificationType
	Title  string
	Estate *residentEstateModels.ResidentEstateShort
}

func NewNotificationWorker(logger *zap.Logger, centrifugoRepo notificationRepository.NotificationRepository) *NotificationWorker {
	return &NotificationWorker{
		logger:                logger,
		cRepo:                 centrifugoRepo,
		activeAutoSearchUsers: make(map[string]struct{}),
		sendChan:              make(chan preparePayload, 1000),
		stopChan:              make(chan struct{}),
		client:                &http.Client{Timeout: 10 * time.Second},
	}
}

func (w *NotificationWorker) Start(ctx context.Context) {
	w.wg.Add(2)
	go w.refreshLoop(ctx)
	go w.processLoop(ctx)
	w.logger.Info("NotificationWorker started")
}

func (w *NotificationWorker) Stop() {
	close(w.stopChan)
	w.wg.Wait()
	w.logger.Info("NotificationWorker stopped")
}

func (w *NotificationWorker) refreshLoop(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		case <-ticker.C:
			w.refresh()
		}
	}
}

func (w *NotificationWorker) refresh() {
	w.mu.Lock()
	w.autoSearchWait = true
	defer func() { w.autoSearchWait = false; w.mu.Unlock() }()

	channels, err := w.cRepo.GetActiveChannels("autosearch:*")
	if err != nil {
		w.logger.Error("Failed to get active channels", zap.Error(err))
		return
	}

	active := make(map[string]struct{})
	for _, ch := range channels {
		active[ch] = struct{}{}
	}

	w.activeAutoSearchUsers = active
}

func (w *NotificationWorker) SendToUsers(
	estate *residentEstateModels.ResidentEstateShort,
	settings []autoSearchDomain.UserSettings,
	title string,
	notificationType notificationDomain.NotificationType,
) {
	w.logger.Debug("Worker.SendToUsers", zap.Any("estate", estate), zap.Any("settings", settings))
	w.sendChan <- preparePayload{
		Type:     notificationType,
		Estate:   estate,
		Title:    title,
		Settings: settings,
	}
}

func (w *NotificationWorker) processLoop(ctx context.Context) {
	defer w.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		case payload := <-w.sendChan:
			w.logger.Debug("Worker.processLoop", zap.Any("payload := <-w.sendChan", payload))
			w.handleSend(payload)
		}
	}
}

func (w *NotificationWorker) handleSend(payload preparePayload) {
	channelsWs := []string{}
	for _, s := range payload.Settings {
		if s.ChannelType == "ws" {
			chName := fmt.Sprintf("autosearch:%d", s.UserID)

			w.mu.RLock()
			_, isActive := w.activeAutoSearchUsers[chName]
			w.mu.RUnlock()

			if !isActive {
				w.logger.Debug("User is not active", zap.Int("user_id", s.UserID))
				continue
			} else {
				w.logger.Debug("User is active", zap.Int("user_id", s.UserID))
			}

			channelsWs = append(channelsWs, chName)

		} else {
			w.logger.Info("Send other channel", zap.String("channel", string(s.ChannelType)))
			// Можно реализовать Telegram и т.д.
		}

	}
	// Отправка в вс
	err := w.cRepo.Broadcast(channelsWs, sendPayload{
		Type:   payload.Type,
		Title:  payload.Title,
		Estate: payload.Estate,
	})
	if err != nil {
		w.logger.Error("Error broadcast", zap.Error(err))
	}
}
