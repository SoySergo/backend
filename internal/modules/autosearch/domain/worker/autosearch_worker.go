package autoSearchWorkerDomain

import (
	"context"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
)

type AutoSearchWorker interface {
	Send(autoSearchDomain.PropertyMatchCriteria) bool
	Start(ctx context.Context)
	Stop()
	processing()
	flushForce()
	saveBatch([]autoSearchDomain.ProcessedData)
}
