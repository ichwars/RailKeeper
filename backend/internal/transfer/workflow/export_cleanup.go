package workflow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"railkeeper/backend/internal/transfer"
)

type exportCleanupRepository interface {
	ListExpiredExports(context.Context, string, string, int) ([]transfer.ExpiredExport, error)
	DeleteExpiredExport(context.Context, string, string, string) error
	HasExportArtifactPath(context.Context, string) (bool, error)
}

type exportCleanupStore interface {
	RemoveExpiredExport(string) error
	RemoveOrphanExports(context.Context, time.Time, func(context.Context, string) (bool, error)) error
}

func (s *Service) CleanupExports(ctx context.Context) error {
	repository, repoOK := s.repository.(exportCleanupRepository)
	files, filesOK := s.files.(exportCleanupStore)
	if !repoOK || !filesOK {
		return ErrDataTransferExportUnavailable
	}
	now := time.Now().UTC()
	cutoff := now.Add(-transfer.ExportRetention).Format(time.RFC3339)
	abandoned := now.Add(-transfer.AbandonedExportAge)
	abandonedCutoff := abandoned.Format(time.RFC3339)
	expired, err := repository.ListExpiredExports(ctx, cutoff, abandonedCutoff, 100)
	if err != nil {
		return err
	}
	var failures error
	for _, export := range expired {
		if ctx.Err() != nil {
			return errors.Join(failures, ctx.Err())
		}
		if export.RelativePath != "" {
			if err := files.RemoveExpiredExport(export.RelativePath); err != nil {
				failures = errors.Join(failures, fmt.Errorf("remove expired export %s: %w", export.JobID, err))
				continue
			}
		}
		if err := repository.DeleteExpiredExport(ctx, export.JobID, cutoff, abandonedCutoff); err != nil {
			failures = errors.Join(failures, fmt.Errorf("delete expired export %s: %w", export.JobID, err))
		}
	}
	return errors.Join(failures, files.RemoveOrphanExports(ctx, abandoned, repository.HasExportArtifactPath))
}
