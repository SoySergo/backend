package workerCleaner

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// const (
// 	cleanInterval = 24 * time.Hour
// )

func (c *Cleaner) Start(ctx context.Context) {
	c.clean(ctx)

	ticker := time.NewTicker(c.interval)

	go func() {
		for {
			select {
			case <-ctx.Done():
				c.logger.Info("Cleaner остановлен по сигналу контекста")
				ticker.Stop()
				return
			case <-ticker.C:
				c.clean(ctx)
			}
		}
	}()
}

func (c *Cleaner) clean(ctx context.Context) {
	deleted, err := c.service.DeleteNoUsed(ctx)
	if err != nil {
		c.logger.Error("Ошибка при очистке raw geometry", zap.Error(err))
		return
	}
	c.logger.Info("Очистка raw geometry завершена", zap.Int64("удалено", deleted))
}
