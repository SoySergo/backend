package markerWorker

import (
	"context"
	"fmt"
	"sync"
	"time"

	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	markerRepository "github.com/SoySergo/backend/internal/modules/markers/repository"
	"go.uber.org/zap"
)

type MarkerWorker struct {
	repo           *markerRepository.MarkerRepository
	logger         *zap.Logger
	operationsChan chan *markerDomain.MarkerOperation
	pendingOps     map[string]*markerDomain.MarkerOperation // key: userID_estateID
	mu             sync.RWMutex
	stopChan       chan struct{}
	wg             sync.WaitGroup
}

func NewMarkerWorker(repo *markerRepository.MarkerRepository, logger *zap.Logger) *MarkerWorker {
	return &MarkerWorker{
		repo:           repo,
		logger:         logger,
		operationsChan: make(chan *markerDomain.MarkerOperation, 1000),
		pendingOps:     make(map[string]*markerDomain.MarkerOperation),
		stopChan:       make(chan struct{}),
	}
}

// Start запускает воркер
func (w *MarkerWorker) Start(ctx context.Context) {
	w.wg.Add(1)
	go w.processOperations(ctx)
	w.logger.Info("marker worker started")
}

// Stop останавливает воркер
func (w *MarkerWorker) Stop() {
	close(w.stopChan)
	w.wg.Wait()
	w.logger.Info("marker worker stopped")
}

// AddOperation добавляет операцию в очередь
func (w *MarkerWorker) AddOperation(op *markerDomain.MarkerOperation) {
	select {
	case w.operationsChan <- op:
		w.logger.Debug("operation added to queue", zap.String("type", op.Type))
	default:
		w.logger.Warn("operations channel is full, dropping operation")
	}
}

// GetPendingMarker возвращает отложенный маркер если он есть
func (w *MarkerWorker) GetPendingMarker(userID int, residentEstateID uint64) *markerDomain.Marker {
	w.mu.RLock()
	defer w.mu.RUnlock()

	key := w.makeKey(userID, residentEstateID)
	if op, exists := w.pendingOps[key]; exists {
		return &markerDomain.Marker{
			Type:             op.MarkerType,
			UserID:           op.UserID,
			ResidentEstateID: op.ResidentEstateID,
			DateUpdate:       op.Timestamp,
		}
	}
	return nil
}

// GetAllPendingMarkers возвращает все отложенные маркеры
func (w *MarkerWorker) GetAllPendingMarkers() []*markerDomain.Marker {
	w.mu.RLock()
	defer w.mu.RUnlock()

	markers := make([]*markerDomain.Marker, 0, len(w.pendingOps))
	for _, op := range w.pendingOps {
		markers = append(markers, &markerDomain.Marker{
			Type:             op.MarkerType,
			UserID:           op.UserID,
			ResidentEstateID: op.ResidentEstateID,
			DateUpdate:       op.Timestamp,
		})
	}
	return markers
}

func (w *MarkerWorker) processOperations(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.flushPendingOperationsForce()
			return
		case <-w.stopChan:
			w.flushPendingOperations(ctx)
			return
		case op := <-w.operationsChan:
			w.addToPending(op)
		case <-ticker.C:
			w.flushPendingOperations(ctx)
		}
	}
}

func (w *MarkerWorker) addToPending(op *markerDomain.MarkerOperation) {
	w.mu.Lock()
	defer w.mu.Unlock()

	key := w.makeKey(op.UserID, op.ResidentEstateID)
	w.pendingOps[key] = op
}

func (w *MarkerWorker) flushPendingOperations(ctx context.Context) {
	w.mu.Lock()
	if len(w.pendingOps) == 0 {
		w.mu.Unlock()
		return
	}

	operations := make([]*markerDomain.MarkerOperation, 0, len(w.pendingOps))
	for _, op := range w.pendingOps {
		operations = append(operations, op)
	}
	w.pendingOps = make(map[string]*markerDomain.MarkerOperation)
	w.mu.Unlock()

	if len(operations) > 0 {
		err := w.repo.BatchUpsertMarkers(ctx, operations)
		if err != nil {
			w.logger.Error("failed to flush pending operations", zap.Error(err))
			// Возвращаем операции обратно в очередь при ошибке
			w.mu.Lock()
			for _, op := range operations {
				key := w.makeKey(op.UserID, op.ResidentEstateID)
				w.pendingOps[key] = op
			}
			w.mu.Unlock()
		} else {
			w.logger.Info("flushed pending operations", zap.Int("count", len(operations)))
		}
	}
}

func (w *MarkerWorker) makeKey(userID int, residentEstateID uint64) string {
	return fmt.Sprintf("%d_%d", userID, residentEstateID)
}

func (w *MarkerWorker) flushPendingOperationsForce() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	w.flushPendingOperations(ctx)
}
