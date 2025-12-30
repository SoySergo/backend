package autoSearchWorker

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainRepository "github.com/SoySergo/backend/internal/modules/autosearch/domain/repository"
	autoSearchTemplate "github.com/SoySergo/backend/internal/modules/autosearch/template"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	markerService "github.com/SoySergo/backend/internal/modules/markers/service"
	notificationDomain "github.com/SoySergo/backend/internal/modules/notification/domain"
	notificationService "github.com/SoySergo/backend/internal/modules/notification/service"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	residentEstateDomainService "github.com/SoySergo/backend/internal/modules/resident_estate/domain/service"
	residentEstateQueue "github.com/SoySergo/backend/internal/modules/resident_estate/queue"
	"github.com/SoySergo/backend/internal/utils/formater"
	"go.uber.org/zap"
)

// Добавить логику для отредактированного объекта

// PropertyMatchWorker воркер для автоподбора
type PropertyMatchWorker struct {
	residentEstateService residentEstateDomainService.ResidentEstateService
	autoSearchRepo        autoSearchDomainRepository.AutoSearchRepository
	settingsRepo          autoSearchDomainRepository.SettingsRepository
	residentEstateQueueMQ *residentEstateQueue.PropertyMatchQueue
	markersSvc            *markerService.MarkerService
	notification          notificationService.NotificationService
	logger                *zap.Logger
	saveChan              chan map[uint64]autoSearchDomain.UserSettings // канал для данных на сохранение
	stopChan              chan struct{}
	wg                    sync.WaitGroup
	mu                    sync.Mutex
	saveBuffer            map[uint64][]autoSearchDomain.UserSettings // буфер для данных на сохранение
	batchSize             int                                        // максимальный размер пачки (100)
	inputInterval         time.Duration                              // интервал обработки входящих данных (3 сек)
	saveInterval          time.Duration                              // интервал обработки сохранения (10 сек)
}

// NewPropertyMatchWorker создает новый воркер
func NewPropertyMatchWorker(
	residentEstateService residentEstateDomainService.ResidentEstateService,
	residentEstateQueueMQ *residentEstateQueue.PropertyMatchQueue,
	autoSearchRepo autoSearchDomainRepository.AutoSearchRepository,
	settingsRepo autoSearchDomainRepository.SettingsRepository,
	markersSvc *markerService.MarkerService,
	notification notificationService.NotificationService,
	logger *zap.Logger,
) *PropertyMatchWorker {
	return &PropertyMatchWorker{
		residentEstateService: residentEstateService,
		autoSearchRepo:        autoSearchRepo,
		settingsRepo:          settingsRepo,
		residentEstateQueueMQ: residentEstateQueueMQ,
		markersSvc:            markersSvc,
		notification:          notification,
		logger:                logger,
		saveChan:              make(chan map[uint64]autoSearchDomain.UserSettings, 1000),
		stopChan:              make(chan struct{}),
		saveBuffer:            make(map[uint64][]autoSearchDomain.UserSettings, 0),
		batchSize:             100,
		inputInterval:         3 * time.Second,
		saveInterval:          10 * time.Second,
	}
}

// Start запускает воркер
func (w *PropertyMatchWorker) Start(ctx context.Context) {
	w.wg.Add(2) // два фоновых процесса
	go w.inputProcess(ctx)
	go w.saveProcess(ctx)
	w.logger.Info("property match worker started")
}

// Stop останавливает воркер
func (w *PropertyMatchWorker) Stop() {
	close(w.stopChan)
	w.wg.Wait()
	w.logger.Info("property match worker stopped")
}

// EmergencyStop экстренное закрытие с сохранением необработанных данных
func (w *PropertyMatchWorker) EmergencyStop(ctx context.Context) {
	w.logger.Warn("emergency stop initiated")

	// Останавливаем воркер
	close(w.stopChan)
	w.wg.Wait()

	// Сохраняем все необработанные данные
	w.processSaveBuffer(ctx)

	w.logger.Info("emergency stop completed")
}

// AddSave добавляет элемент в канал для сохранения
func (w *PropertyMatchWorker) AddSave(item map[uint64]autoSearchDomain.UserSettings) {
	select {
	case w.saveChan <- item:
		w.logger.Debug("property match item added to save queue")
	default:
		w.logger.Warn("save queue full, dropping item")
	}
}

// inputProcess фоновый процесс обработки входящих данных (каждые 3 секунды)
func (w *PropertyMatchWorker) inputProcess(ctx context.Context) {
	defer w.wg.Done()
	ticker := time.NewTicker(w.inputInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("input process stopped by context")
			return
		case <-w.stopChan:
			w.logger.Info("input process stopped")
			return
		case <-ticker.C:
			savedBuffer, updatedBuffer := w.residentEstateQueueMQ.TakeAll()
			w.processInputBuffer(ctx, savedBuffer)
			w.ProcessInputUpdateBuffer(ctx, updatedBuffer)
		}
	}
}

// saveProcess фоновый процесс обработки сохранения данных (каждые 10 секунд)
func (w *PropertyMatchWorker) saveProcess(ctx context.Context) {
	defer w.wg.Done()
	ticker := time.NewTicker(w.saveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.processSaveBuffer(ctx)
			w.logger.Info("save process stopped by context")
			return
		case <-w.stopChan:
			w.processSaveBuffer(ctx)
			w.logger.Info("save process stopped")
			return
		case item := <-w.saveChan:
			w.addToSaveBuffer(item)
		case <-ticker.C:
			w.processSaveBuffer(ctx)
		}
	}
}

// preprocessInputUpdateBuffer
func (w *PropertyMatchWorker) ProcessInputUpdateBuffer(ctx context.Context, buffer []autoSearchDomain.UpdatedPropertyMatchCriteria) {
	if len(buffer) == 0 {
		return
	}

	var estateIDs []uint64
	var b []autoSearchDomain.PropertyMatchCriteria
	upFields := make(map[uint64][]residentEstateDomain.ChangedFields, 0)
	for _, obj := range buffer {
		estateIDs = append(estateIDs, obj.PropertyMatchCriteria.ID)
		b = append(b, obj.PropertyMatchCriteria)
		upFields[obj.PropertyMatchCriteria.ID] = obj.Fields
	}

	w.logger.Debug("EstateIDs", zap.Any("estateIds", estateIDs))

	markers, err := w.markersSvc.GetMarkersByEstateIDs(ctx, estateIDs)
	if err != nil {
		w.logger.Debug("Not found user markers in autosearch proccess update buffer", zap.Error(err))
	}

	activeUsers, err := w.autoSearchRepo.ActiveUsersFromPropertiesMatchCriterias(ctx, b)
	if err != nil {
		w.logger.Error("Error getting active users in worker", zap.Error(err))
		return
	}

	for estateID, settings := range activeUsers {
		estate, err := w.residentEstateService.GetShortEstateDetails(ctx, estateID)
		if err != nil {
			w.logger.Error("Error getting estate", zap.Error(err))
			continue
		}

		langs := make(map[string]struct{})
		for _, s := range settings {
			langs[s.Lang] = struct{}{}
		}

		// Получаем локализованные объекты по языкам
		localizedEstates := make(map[string]residentEstateModels.ResidentEstateShort)
		for lang := range langs {
			localizedEstates[lang] = estate.ToResidentEstateShort(lang)
		}

		markedUser := make(map[markerDomain.MarkerType][]autoSearchDomain.UserSettings)
		markedUserIDs := make(map[int]struct{})

		for _, v := range markers {
			for _, vu := range settings {
				if v.UserID == vu.UserID {
					w.logger.Debug("marker and settings",
						zap.Int("userSettID", vu.UserID),
						zap.Int("userMarkID", v.UserID))
					markedUser[v.Type] = append(markedUser[v.Type], vu)
					markedUserIDs[vu.UserID] = struct{}{}
				}
			}
		}

		fields := upFields[estateID]
		priceGroups := make(map[string][]autoSearchDomain.UserSettings)

		// Маркированные
		for mType, users := range markedUser {
			for _, field := range fields {
				if field.New.Field != "price" {
					continue
				}

				for _, user := range users {
					oldPrice := formater.FormatPrice(field.Old.Value, "€")
					newPrice := formater.FormatPrice(field.New.Value, "€")
					title := autoSearchTemplate.GetPriceChangedTitle(user.Lang, mType, true, oldPrice, newPrice)
					priceGroups[title] = append(priceGroups[title], user)
				}
			}
		}

		// Отправка по тайтлам с учётом локализации
		for title, group := range priceGroups {
			lang := group[0].Lang
			estateLang := localizedEstates[lang]
			w.notification.SendToUsers(
				&estateLang,
				group,
				title,
				notificationDomain.NotificationTypePriceChanged,
			)
		}

		// Немаркированные
		var unmarkedUsers []autoSearchDomain.UserSettings
		for _, vu := range settings {
			if _, exists := markedUserIDs[vu.UserID]; !exists {
				unmarkedUsers = append(unmarkedUsers, vu)
			}
		}

		if len(unmarkedUsers) > 0 {
			unmarkedGroups := make(map[string][]autoSearchDomain.UserSettings)

			for _, field := range fields {
				if field.New.Field != "price" {
					continue
				}

				for _, user := range unmarkedUsers {
					oldPrice := formater.FormatPrice(field.Old.Value, "€")
					newPrice := formater.FormatPrice(field.New.Value, "€")
					title := autoSearchTemplate.GetPriceChangedTitle(user.Lang, markerDomain.MarkerTypeNoView, false, oldPrice, newPrice)
					unmarkedGroups[title] = append(unmarkedGroups[title], user)
				}
			}

			for title, group := range unmarkedGroups {
				lang := group[0].Lang
				estateLang := localizedEstates[lang]
				w.notification.SendToUsers(
					&estateLang,
					group,
					title,
					notificationDomain.NotificationTypePriceChanged,
				)
			}
		}

		// Добавление в подборку
		for _, userSettings := range settings {
			w.AddSave(map[uint64]autoSearchDomain.UserSettings{
				estateID: userSettings,
			})
		}
	}

}

// processInputBuffer обрабатывает буфер входящих данных
func (w *PropertyMatchWorker) processInputBuffer(ctx context.Context, buffer []autoSearchDomain.PropertyMatchCriteria) {
	if len(buffer) == 0 {
		return
	}

	w.logger.Info("processing input buffer", zap.Int("count", len(buffer)))

	activeUsers, err := w.autoSearchRepo.ActiveUsersFromPropertiesMatchCriterias(ctx, buffer)
	if err != nil {
		w.logger.Error("Error getting active users in worker", zap.Error(err))
		return
	}

	for estateID, settings := range activeUsers {
		estate, err := w.residentEstateService.GetShortEstateDetails(ctx, estateID)
		if err != nil {
			w.logger.Error("Error getting estate", zap.Error(err))
			continue
		}

		// Собираем список всех уникальных языков
		langs := make(map[string]struct{})
		for _, s := range settings {
			langs[s.Lang] = struct{}{}
		}

		// Локализуем объекты
		localizedEstates := make(map[string]residentEstateModels.ResidentEstateShort)
		for lang := range langs {
			localizedEstates[lang] = estate.ToResidentEstateShort(lang)
		}

		senderGroups := make(map[string][]autoSearchDomain.UserSettings)

		for _, user := range settings {
			price := formater.FormatPrice(strconv.Itoa(estate.Price), "€")
			template := autoSearchTemplate.GetNewObjectTemplate(user.Lang)
			title := fmt.Sprintf(template, price)

			senderGroups[title] = append(senderGroups[title], user)
		}

		// Отправляем группами по заголовку, но с локализованным объектом
		for title, group := range senderGroups {
			lang := group[0].Lang
			estateLang := localizedEstates[lang]

			w.notification.SendToUsers(
				&estateLang,
				group,
				title,
				notificationDomain.NotificationTypePropertyAdded,
			)
		}

		// Добавление в подборку
		for _, userSettings := range settings {
			w.AddSave(map[uint64]autoSearchDomain.UserSettings{
				estateID: userSettings,
			})
		}
	}
}

// addToSaveBuffer добавляет элемент в буфер для сохранения
func (w *PropertyMatchWorker) addToSaveBuffer(item map[uint64]autoSearchDomain.UserSettings) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Объединяем новые данные с существующими в буфере
	for userID, userSettings := range item {
		if _, exists := w.saveBuffer[userID]; !exists {
			w.saveBuffer[userID] = make([]autoSearchDomain.UserSettings, 0)
		}
		w.saveBuffer[userID] = append(w.saveBuffer[userID], userSettings)
	}
}

// processSaveBuffer обрабатывает буфер данных для сохранения
func (w *PropertyMatchWorker) processSaveBuffer(ctx context.Context) {
	w.mu.Lock()
	if len(w.saveBuffer) == 0 {
		w.mu.Unlock()
		return
	}

	// Формируем дату для сохранения
	var data []autoSearchDomain.SaveToList
	for estateID, userSettings := range w.saveBuffer {
		// var item autoSearchDomain.SaveToList
		for _, s := range userSettings {
			data = append(data, autoSearchDomain.SaveToList{
				SettingsID: s.ID,
				FilterID:   s.FilterID,
				EstateID:   estateID,
				UserID:     s.UserID,
			})
		}

	}

	// Очищаем буфер
	w.saveBuffer = make(map[uint64][]autoSearchDomain.UserSettings)
	w.mu.Unlock()

	w.logger.Info("processing save buffer",
		zap.Int("total_records", len(data)))

	// Сохраняем
	w.saveCollection(ctx, data)
}

// saveCollection сохраняет коллекцию
func (w *PropertyMatchWorker) saveCollection(ctx context.Context, items []autoSearchDomain.SaveToList) {
	if len(items) == 0 {
		return
	}

	err := w.autoSearchRepo.SaveCollection(ctx, items)
	if err != nil {
		w.logger.Error("failed to save collection",
			zap.Error(err),
			zap.Int("users", len(items)))
	} else {
		w.logger.Info("successfully saved collection",
			zap.Int("users", len(items)))
	}
}
