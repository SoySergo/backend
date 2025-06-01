package modules

import (
	"context"
	"time"

	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	ResidentEstateService "github.com/SoySergo/backend/internal/modules/resident_estate/service"
	"github.com/SoySergo/backend/internal/queue"
	"github.com/SoySergo/backend/internal/worker"
	workerCleaner "github.com/SoySergo/backend/internal/worker/cleaner"
	"go.uber.org/zap"
)

func RegisterWorkers(
	ctx context.Context,
	logger *zap.Logger,
	queues *queue.Queues,
	residentEstateService ResidentEstateService.ParseResidentEstateService,
	filterGeomService filterDomainService.FilterGeometryService,
) {
	go worker.StartSaveWorker(
		ctx,
		queues.SaveResidentQueue,
		residentEstateService,
		logger,
	)

	cleaner := workerCleaner.NewCleaner(logger, filterGeomService, 24*time.Hour)
	cleaner.Start(ctx)
}
