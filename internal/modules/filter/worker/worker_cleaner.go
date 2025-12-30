package filterWorker

import (
	"context"
	"sync"
	"time"

	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	"go.uber.org/zap"
)

type FilterCleaner struct {
	logger   *zap.Logger
	service  filterDomainService.FilterGeometryService
	interval time.Duration

	stopChan chan struct{}
	wg       sync.WaitGroup
}

func NewCleaner(
	logger *zap.Logger,
	service filterDomainService.FilterGeometryService,
	interval time.Duration,
) *FilterCleaner {
	return &FilterCleaner{
		logger:   logger,
		service:  service,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

// Start запускает фоновую очистку
func (c *FilterCleaner) Start(ctx context.Context) {
	c.wg.Add(1)

	go func() {
		defer c.wg.Done()

		ticker := time.NewTicker(c.interval)
		defer ticker.Stop()

		c.logger.Info("FilterCleaner запущен")

		for {
			select {
			case <-ctx.Done():
				c.logger.Info("FilterCleaner остановлен по сигналу контекста")
				c.clean(context.Background())
				return
			case <-c.stopChan:
				c.logger.Info("FilterCleaner остановлен вручную")
				c.clean(context.Background())
				return
			case <-ticker.C:
				c.clean(ctx)
			}
		}
	}()
}

// Stop завершает работу воркера корректно
func (c *FilterCleaner) Stop() {
	close(c.stopChan)
	c.wg.Wait()
	c.logger.Info("FilterCleaner завершил работу")
}

// clean выполняет удаление неиспользуемых геометрий
func (c *FilterCleaner) clean(ctx context.Context) {
	deleted, err := c.service.DeleteNoUsed(ctx)
	if err != nil {
		c.logger.Error("Ошибка при очистке raw geometry", zap.Error(err))
		return
	}
	c.logger.Info("Очистка raw geometry завершена", zap.Int64("удалено", deleted))
}
