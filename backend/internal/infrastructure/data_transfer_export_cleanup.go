package infrastructure

import (
	"context"
	"fmt"

	"railkeeper/backend/internal/transfer"
)

func (repository *DataTransferRepository) ListExpiredExports(
	ctx context.Context, cutoff, abandonedCutoff string, limit int,
) ([]transfer.ExpiredExport, error) {
	rows, err := repository.db.QueryContext(ctx, `
SELECT job.id, COALESCE(artifact.relative_path, '')
FROM data_transfer_jobs job
LEFT JOIN data_transfer_artifacts artifact ON artifact.job_id=job.id AND artifact.deleted_at IS NULL
WHERE job.direction='export' AND (
  (job.state='running' AND job.updated_at <= ?) OR (job.state<>'running' AND job.updated_at <= ?)
)
ORDER BY job.updated_at, job.id
LIMIT ?`, abandonedCutoff, cutoff, limit)
	if err != nil {
		return nil, fmt.Errorf("list expired exports: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var exports []transfer.ExpiredExport
	for rows.Next() {
		var export transfer.ExpiredExport
		if err := rows.Scan(&export.JobID, &export.RelativePath); err != nil {
			return nil, fmt.Errorf("scan expired export: %w", err)
		}
		exports = append(exports, export)
	}
	return exports, rows.Err()
}

func (repository *DataTransferRepository) DeleteExpiredExport(
	ctx context.Context, id, cutoff, abandonedCutoff string,
) error {
	_, err := repository.db.ExecContext(ctx, `
DELETE FROM data_transfer_jobs WHERE id=? AND direction='export' AND (
  (state='running' AND updated_at <= ?) OR (state<>'running' AND updated_at <= ?)
)`, id, abandonedCutoff, cutoff)
	return err
}

func (repository *DataTransferRepository) HasExportArtifactPath(ctx context.Context, relativePath string) (bool, error) {
	var exists bool
	err := repository.db.QueryRowContext(ctx, `
SELECT EXISTS(SELECT 1 FROM data_transfer_artifacts WHERE relative_path=?)`, relativePath).Scan(&exists)
	return exists, err
}
