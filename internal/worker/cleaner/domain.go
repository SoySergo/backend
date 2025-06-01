package workerCleaner

import (
	"time"

	filterDomainService "github.com/SoySergo/backend/internal/modules/filter/domain/service"
	"go.uber.org/zap"
)

type Cleaners interface {
	CleanRawGeometry(cleanInterval time.Time)
}

type Cleaner struct {
	logger   *zap.Logger
	service  filterDomainService.FilterGeometryService
	interval time.Duration
}

func NewCleaner(logger *zap.Logger, service filterDomainService.FilterGeometryService, interval time.Duration) *Cleaner {
	return &Cleaner{logger: logger, service: service, interval: interval}
}
