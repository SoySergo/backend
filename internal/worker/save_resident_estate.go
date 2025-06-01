package worker

import (
	"context"
	"time"

	rEstate "github.com/SoySergo/backend/internal/modules/resident_estate/domain"
	residentEstateSerivce "github.com/SoySergo/backend/internal/modules/resident_estate/service"

	"go.uber.org/zap"
)

const (
	maxBatchSize  = 100
	flushInterval = 2 * time.Minute
)

func StartSaveWorker(
	ctx context.Context,
	queue <-chan rEstate.ResidentEstatePrepare,
	residentEstateService residentEstateSerivce.ParseResidentEstateService,
	logger *zap.Logger) {

	batch := make([]rEstate.ResidentEstatePrepare, 0, maxBatchSize)
	timer := time.NewTimer(flushInterval)

	logger.Info("[SaveWorker] Старт воркера сохранения данных...")

	for {
		select {
		case <-ctx.Done():
			logger.Info("[SaveWorker] Получен сигнал завершения — сохраняем оставшиеся данные...")
			flushBatch(batch, residentEstateService, logger, "shutdown")
			return
		case obj, ok := <-queue:
			if !ok {
				logger.Info("[SaveWorker] Очередь закрыта. Сохраняем оставшиеся данные, если есть...")
				flushBatch(batch, residentEstateService, logger, "queue closed")
				return
			}

			batch = append(batch, obj)
			logger.Debug("[SaveWorker] Получен новый объект", zap.Int("batch_size", len(batch)))

			if len(batch) >= maxBatchSize {
				logger.Debug("[SaveWorker] Достигнут лимит размера батча, инициируем сохранение", zap.Int("batch_size", len(batch)))
				flushBatch(batch, residentEstateService, logger, "batch size limit")
				batch = batch[:0]
				resetTimer(timer)
			}

		case <-timer.C:
			if len(batch) > 0 {
				logger.Debug("[SaveWorker] Таймер истек, инициируем сохранение", zap.Int("batch_size", len(batch)))
				flushBatch(batch, residentEstateService, logger, "timer expired")
				batch = batch[:0]
			} else {
				logger.Debug("[SaveWorker] Таймер истек, но батч пуст — ничего не сохраняем")
			}
			resetTimer(timer)
		}
	}
}

func flushBatch(batch []rEstate.ResidentEstatePrepare, serv residentEstateSerivce.ParseResidentEstateService, logger *zap.Logger, reason string) {
	if len(batch) == 0 {
		logger.Debug("[flushBatch] Пустой батч — ничего не сохраняем")
		return
	}

	logger.Debug("[flushBatch] Начало сохранения батча", zap.Int("batch_size", len(batch)), zap.String("reason", reason))

	ctx := context.Background()

	err := serv.SaveBatch(ctx, batch)
	if err != nil {
		logger.Error("Ошибка при сохранении resident estate батчем", zap.Error(err), zap.Int("batch_size", len(batch)))
	} else {
		logger.Info("Успешно сохранён батч resident estate", zap.Int("saved_count", len(batch)), zap.String("reason", reason))
	}
}

func resetTimer(t *time.Timer) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(flushInterval)
}
