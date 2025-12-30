package markerService

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	markerRepository "github.com/SoySergo/backend/internal/modules/markers/repository"
	markerWorker "github.com/SoySergo/backend/internal/modules/markers/worker"
	"go.uber.org/zap"
)

type MarkerService struct {
	repo   *markerRepository.MarkerRepository
	worker *markerWorker.MarkerWorker
	logger *zap.Logger
}

func NewMarkerService(repo *markerRepository.MarkerRepository, worker *markerWorker.MarkerWorker, logger *zap.Logger) *MarkerService {
	return &MarkerService{
		repo:   repo,
		worker: worker,
		logger: logger,
	}
}

// CreateOrUpdateMarker создает или обновляет маркер
func (s *MarkerService) CreateOrUpdateMarker(ctx context.Context, userID int, residentEstateID uint64, markerType markerDomain.MarkerType) error {
	if markerType == "" {
		markerType = markerDomain.MarkerTypeView
	}

	operation := &markerDomain.MarkerOperation{
		Type:             "create",
		UserID:           userID,
		ResidentEstateID: residentEstateID,
		MarkerType:       markerType,
		Timestamp:        time.Now(),
	}

	s.worker.AddOperation(operation)
	s.logger.Info("marker operation queued",
		zap.Int("user_id", userID),
		zap.Uint64("estate_id", residentEstateID),
		zap.String("type", string(markerType)))

	return nil
}

// UpdateMarkerType обновляет тип маркера
func (s *MarkerService) UpdateMarkerType(ctx context.Context, userID int, residentEstateID uint64, markerType markerDomain.MarkerType) error {
	operation := &markerDomain.MarkerOperation{
		Type:             "update",
		UserID:           userID,
		ResidentEstateID: residentEstateID,
		MarkerType:       markerType,
		Timestamp:        time.Now(),
	}

	s.worker.AddOperation(operation)
	s.logger.Info("marker update operation queued",
		zap.Int("user_id", userID),
		zap.Uint64("estate_id", residentEstateID),
		zap.String("type", string(markerType)))

	return nil
}

// GetMarkersByUserID получает маркеры пользователя
func (s *MarkerService) GetMarkersByUserID(ctx context.Context, userID int) ([]*markerDomain.Marker, error) {
	filter := &markerDomain.MarkerFilter{
		UserID: &userID,
	}

	// Получаем маркеры из БД
	dbMarkers, err := s.repo.GetMarkersByFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Получаем отложенные маркеры из воркера
	pendingMarkers := s.worker.GetAllPendingMarkers()

	// Объединяем результаты
	result := s.mergeMarkers(dbMarkers, pendingMarkers, filter)

	s.logger.Info("retrieved markers for user",
		zap.Int("user_id", userID),
		zap.Int("db_count", len(dbMarkers)),
		zap.Int("pending_count", len(pendingMarkers)),
		zap.Int("total_count", len(result)))

	return result, nil
}

// GetMarkersByEstateIDs получает маркеры по ID объектов недвижимости
func (s *MarkerService) GetMarkersByEstateIDs(ctx context.Context, estateIDs []uint64) ([]*markerDomain.Marker, error) {
	if len(estateIDs) == 0 {
		return nil, errors.NewBadRequestError(nil, "список ID объектов недвижимости не может быть пустым")
	}

	filter := &markerDomain.MarkerFilter{
		ResidentEstateIDs: estateIDs,
	}

	dbMarkers, err := s.repo.GetMarkersByFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	pendingMarkers := s.worker.GetAllPendingMarkers()
	result := s.mergeMarkers(dbMarkers, pendingMarkers, filter)

	s.logger.Info("retrieved markers for estates",
		zap.Uint64s("estate_ids", estateIDs),
		zap.Int("total_count", len(result)))

	return result, nil
}

func (s *MarkerService) GetUserMarkers(ctx context.Context, userID int, markerType string) ([]*markerDomain.Marker, error) {
	if userID == 0 || markerType == "" {
		return []*markerDomain.Marker{}, nil
	}

	filter := markerDomain.MarkerFilter{UserID: &userID}

	// Добавляем тип маркера только если это не NoView
	if markerType != string(markerDomain.MarkerTypeNoView) {
		marker := (*markerDomain.MarkerType)(&markerType)
		filter.MarkerType = marker
		s.logger.Debug("marker after validate", zap.Any("marker", marker))
	}

	markers, err := s.GetMarkersByFilter(ctx, filter)
	if err != nil {
		return nil, err // Возвращаем ошибку вместо пустого ответа
	}

	s.logger.Debug("markers response", zap.Any("markers", markers))
	return markers, nil
}

// GetMarkersByUserIDs получает маркеры по ID пользователей
func (s *MarkerService) GetMarkersByUserIDs(ctx context.Context, userIDs []int) ([]*markerDomain.Marker, error) {
	if len(userIDs) == 0 {
		return nil, errors.NewBadRequestError(nil, "список ID пользователей не может быть пустым")
	}

	filter := &markerDomain.MarkerFilter{
		UserIDs: userIDs,
	}

	dbMarkers, err := s.repo.GetMarkersByFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	pendingMarkers := s.worker.GetAllPendingMarkers()
	result := s.mergeMarkers(dbMarkers, pendingMarkers, filter)

	s.logger.Info("retrieved markers for users",
		zap.Ints("user_ids", userIDs),
		zap.Int("total_count", len(result)))

	return result, nil
}

func (s *MarkerService) GetMarkersByFilter(ctx context.Context, filter markerDomain.MarkerFilter) ([]*markerDomain.Marker, error) {
	dbMarkers, err := s.repo.GetMarkersByFilter(ctx, &filter)
	if err != nil {
		return nil, err
	}

	pendingMarkers := s.worker.GetAllPendingMarkers()
	result := s.mergeMarkers(dbMarkers, pendingMarkers, &filter)

	s.logger.Info("retrieved markers for filter",
		zap.Any("filter", filter),
		zap.Int("total_count", len(result)))

	return result, nil
}

// mergeMarkers объединяет маркеры из БД и отложенные маркеры
func (s *MarkerService) mergeMarkers(dbMarkers, pendingMarkers []*markerDomain.Marker, filter *markerDomain.MarkerFilter) []*markerDomain.Marker {
	// Создаем мапу для быстрого поиска маркеров из БД
	dbMarkersMap := make(map[string]*markerDomain.Marker)
	for _, marker := range dbMarkers {
		key := fmt.Sprintf("%d_%d", marker.UserID, marker.ResidentEstateID)
		dbMarkersMap[key] = marker
	}

	// Обрабатываем отложенные маркеры
	for _, pendingMarker := range pendingMarkers {
		// Проверяем соответствие фильтру
		if !s.matchesFilter(pendingMarker, filter) {
			continue
		}

		key := fmt.Sprintf("%d_%d", pendingMarker.UserID, pendingMarker.ResidentEstateID)

		// Если есть более новый отложенный маркер, заменяем
		if dbMarker, exists := dbMarkersMap[key]; exists {
			if pendingMarker.DateUpdate.After(dbMarker.DateUpdate) {
				dbMarkersMap[key] = pendingMarker
			}
		} else {
			dbMarkersMap[key] = pendingMarker
		}
	}

	// Конвертируем мапу обратно в слайс
	result := make([]*markerDomain.Marker, 0, len(dbMarkersMap))
	for _, marker := range dbMarkersMap {
		result = append(result, marker)
	}

	// Сортируем по DateUpdate (новее — раньше)
	sort.Slice(result, func(i, j int) bool {
		return result[i].DateUpdate.After(result[j].DateUpdate)
	})

	return result
}

// matchesFilter проверяет соответствие маркера фильтру
func (s *MarkerService) matchesFilter(marker *markerDomain.Marker, filter *markerDomain.MarkerFilter) bool {
	if filter.UserID != nil && marker.UserID != *filter.UserID {
		return false
	}

	if len(filter.UserIDs) > 0 {
		found := false
		for _, userID := range filter.UserIDs {
			if marker.UserID == userID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if filter.ResidentEstateID != nil && marker.ResidentEstateID != *filter.ResidentEstateID {
		return false
	}

	if len(filter.ResidentEstateIDs) > 0 {
		found := false
		for _, estateID := range filter.ResidentEstateIDs {
			if marker.ResidentEstateID == estateID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if filter.MarkerType != nil && marker.Type != *filter.MarkerType {
		return false
	}

	return true
}
