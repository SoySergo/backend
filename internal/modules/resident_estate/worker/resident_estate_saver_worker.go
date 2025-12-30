package residentEstateWorker

import (
	"context"
	"sync"
	"time"

	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateDomainRepository "github.com/SoySergo/backend/internal/modules/resident_estate/domain/repository"
	"go.uber.org/zap"
)

type ResidentEstateWorker struct {
	repository    residentEstateDomainRepository.ResidentEstateRepository
	logger        *zap.Logger
	queue         chan residentEstateDomain.ResidentEstatePrepare
	stopChan      chan struct{}
	wg            sync.WaitGroup
	batchSize     int
	flushInterval time.Duration
	mu            sync.Mutex
	pendingBatch  []residentEstateDomain.ResidentEstatePrepare
}

func NewResidentEstateWorker(
	repository residentEstateDomainRepository.ResidentEstateRepository,
	logger *zap.Logger,
	batchSize int,
	flushInterval time.Duration,
) *ResidentEstateWorker {
	return &ResidentEstateWorker{
		repository:    repository,
		logger:        logger,
		queue:         make(chan residentEstateDomain.ResidentEstatePrepare, 1000),
		stopChan:      make(chan struct{}),
		batchSize:     batchSize,
		flushInterval: flushInterval,
		pendingBatch:  make([]residentEstateDomain.ResidentEstatePrepare, 0, batchSize),
	}
}

// Start запускает воркер
func (w *ResidentEstateWorker) Start(ctx context.Context) {
	w.wg.Add(1)
	go w.run(ctx)
	w.logger.Info("resident estate worker started")
}

// Stop останавливает воркер
func (w *ResidentEstateWorker) Stop() {
	close(w.stopChan)
	w.wg.Wait()
	w.logger.Info("resident estate worker stopped")
}

// Add добавляет элемент в очередь
func (w *ResidentEstateWorker) Add(item residentEstateDomain.ResidentEstatePrepare) {
	select {
	case w.queue <- item:
		w.logger.Debug("resident estate item added to queue")
	default:
		w.logger.Warn("resident estate queue full, dropping item")
	}
}

func (w *ResidentEstateWorker) run(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(w.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.flushForce()
			return
		case <-w.stopChan:
			w.flush(ctx)
			return
		case item := <-w.queue:
			w.addToBatch(item)
		case <-ticker.C:
			w.flush(ctx)
		}
	}
}

func (w *ResidentEstateWorker) addToBatch(item residentEstateDomain.ResidentEstatePrepare) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.pendingBatch = append(w.pendingBatch, item)
	if len(w.pendingBatch) >= w.batchSize {
		w.logger.Debug("batch size limit reached, flushing")
		batch := w.pendingBatch
		w.pendingBatch = make([]residentEstateDomain.ResidentEstatePrepare, 0, w.batchSize)
		go w.flushBatch(context.Background(), batch)
	}
}

func (w *ResidentEstateWorker) flush(ctx context.Context) {
	w.mu.Lock()
	if len(w.pendingBatch) == 0 {
		w.mu.Unlock()
		return
	}
	batch := w.pendingBatch
	w.pendingBatch = make([]residentEstateDomain.ResidentEstatePrepare, 0, w.batchSize)
	w.mu.Unlock()

	w.flushBatch(ctx, batch)
}

func (w *ResidentEstateWorker) flushForce() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	w.flush(ctx)
}

func (w *ResidentEstateWorker) flushBatch(ctx context.Context, batch []residentEstateDomain.ResidentEstatePrepare) {
	if len(batch) == 0 {
		w.logger.Debug("flushBatch: batch is empty, skipping")
		return
	}

	err := w.repository.SaveBatch(ctx, batch)
	if err != nil {
		w.logger.Error("flushBatch: failed to save resident estate batch", zap.Error(err), zap.Int("count", len(batch)))
	} else {
		w.logger.Info("flushBatch: successfully saved resident estate batch", zap.Int("count", len(batch)))
	}
}
