package workflow

import (
	"context"
	"fmt"
	"time"

	"railkeeper/backend/internal/transfer"
)

const ExportRateWindow = time.Minute

type ExportRateLimiter interface {
	AllowWithGlobal(ctx context.Context, scope, key string, limit, globalLimit int, window time.Duration) (bool, error)
}

type exportRateBudget struct {
	scope        string
	perUserLimit int
	globalLimit  int
}

var (
	exportCreationBudget  = exportRateBudget{scope: "data_transfer_export_create", perUserLimit: 5, globalLimit: 30}
	exportExecutionBudget = exportRateBudget{scope: "data_transfer_export_execute", perUserLimit: 3, globalLimit: 12}
)

func WithExportRateLimiter(limiter ExportRateLimiter) Option {
	return func(service *Service) {
		service.exportRateLimiter = limiter
	}
}

func (s *Service) allowExportAttempt(ctx context.Context, actorUserID string, budget exportRateBudget) error {
	if s.exportRateLimiter == nil {
		return nil
	}
	allowed, err := s.exportRateLimiter.AllowWithGlobal(ctx, budget.scope, actorUserID, budget.perUserLimit,
		budget.globalLimit, ExportRateWindow)
	if err != nil {
		return fmt.Errorf("check export request rate: %w", err)
	}
	if !allowed {
		return transfer.ErrDataTransferExportRateLimited
	}
	return nil
}
