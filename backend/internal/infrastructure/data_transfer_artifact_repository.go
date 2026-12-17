package infrastructure

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"railkeeper/backend/internal/transfer"
)

func (repository *DataTransferRepository) CreateArtifact(
	ctx context.Context,
	artifact transfer.DataTransferArtifact,
) (transfer.DataTransferArtifact, error) {
	artifact.ID = randomID()
	artifact.CreatedAt = timestamp()
	result, err := repository.db.ExecContext(ctx, `
INSERT INTO data_transfer_artifacts(
  id, job_id, relative_path, display_name, mime_type, size_bytes, sha256, deleted_at, created_at
) SELECT ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?
WHERE NOT EXISTS(
  SELECT 1 FROM data_transfer_artifacts WHERE job_id=? AND deleted_at IS NULL
)`, artifact.ID, artifact.JobID, artifact.RelativePath,
		artifact.DisplayName, artifact.MIMEType, artifact.SizeBytes, artifact.SHA256, artifact.DeletedAt,
		artifact.CreatedAt, artifact.JobID)
	if err != nil {
		return transfer.DataTransferArtifact{}, fmt.Errorf("create transfer artifact: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return transfer.DataTransferArtifact{}, fmt.Errorf("read transfer artifact creation result: %w", err)
	}
	if affected != 1 {
		return transfer.DataTransferArtifact{}, transfer.ErrDataTransferConflict
	}
	return artifact, nil
}

func (repository *DataTransferRepository) ListArtifacts(
	ctx context.Context,
) ([]transfer.DataTransferArtifact, error) {
	rows, err := repository.db.QueryContext(ctx, `
SELECT id, job_id, relative_path, display_name, mime_type, size_bytes, sha256,
       COALESCE(deleted_at, ''), created_at
FROM data_transfer_artifacts
ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list transfer artifacts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	artifacts := []transfer.DataTransferArtifact{}
	for rows.Next() {
		artifact := transfer.DataTransferArtifact{}
		if err := rows.Scan(
			&artifact.ID, &artifact.JobID, &artifact.RelativePath, &artifact.DisplayName, &artifact.MIMEType,
			&artifact.SizeBytes, &artifact.SHA256, &artifact.DeletedAt, &artifact.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan transfer artifact: %w", err)
		}
		artifacts = append(artifacts, artifact)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transfer artifacts: %w", err)
	}
	return artifacts, nil
}

func (repository *DataTransferRepository) ClaimExportJob(
	ctx context.Context,
	id string,
) (transfer.DataTransferJob, error) {
	now := time.Now().UTC()
	cutoff := now.Add(-transfer.ExportRetention).Format(time.RFC3339)
	// Reserve a full artifact for each running job until it records its actual size.
	result, err := repository.db.ExecContext(ctx, `
WITH usage AS (
  SELECT COALESCE(SUM(CASE WHEN artifact.id IS NOT NULL THEN artifact.size_bytes
                           WHEN job.state='running' THEN @artifact_limit ELSE 0 END), 0) AS bytes,
         COALESCE(SUM(job.state='running'), 0) AS running,
         COALESCE(SUM(CASE WHEN job.created_by_user_id IS (SELECT created_by_user_id FROM data_transfer_jobs WHERE id=@id)
                       THEN CASE WHEN artifact.id IS NOT NULL THEN artifact.size_bytes
                                 WHEN job.state='running' THEN @artifact_limit ELSE 0 END ELSE 0 END), 0) AS owner_bytes,
         COALESCE(SUM(job.state='running' AND job.created_by_user_id IS
                      (SELECT created_by_user_id FROM data_transfer_jobs WHERE id=@id)), 0) AS owner_running
  FROM data_transfer_jobs job
  LEFT JOIN data_transfer_artifacts artifact ON artifact.job_id=job.id AND artifact.deleted_at IS NULL
  WHERE job.direction='export'
)
UPDATE data_transfer_jobs
SET state='running', stage='snapshot', revision=revision+1, updated_at=@updated
WHERE id=@id AND direction='export' AND state='draft' AND updated_at > @cutoff
  AND EXISTS (
    SELECT 1 FROM usage
    WHERE bytes + @artifact_limit <= @storage_limit AND owner_bytes + @artifact_limit <= @owner_storage_limit
      AND running < @active_limit AND owner_running < @owner_active_limit
  )`, sql.Named("id", id), sql.Named("updated", now.Format(time.RFC3339)), sql.Named("cutoff", cutoff),
		sql.Named("artifact_limit", transfer.MaxExportBytes),
		sql.Named("storage_limit", transfer.MaxStoredExportBytes), sql.Named("owner_storage_limit", transfer.MaxExportBytesPerOwner),
		sql.Named("active_limit", transfer.MaxActiveExports), sql.Named("owner_active_limit", transfer.MaxActiveExportsPerOwner))
	if err != nil {
		return transfer.DataTransferJob{}, fmt.Errorf("claim transfer export job: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return transfer.DataTransferJob{}, fmt.Errorf("read transfer export claim result: %w", err)
	}
	if affected == 0 {
		job, err := repository.GetJob(ctx, id)
		if err != nil {
			return transfer.DataTransferJob{}, err
		}
		if job.Direction != transfer.TransferExport || job.State != transfer.TransferJobDraft {
			return transfer.DataTransferJob{}, transfer.ErrDataTransferConflict
		}
		if job.UpdatedAt <= cutoff {
			return transfer.DataTransferJob{}, transfer.ErrDataTransferNotFound
		}
		return transfer.DataTransferJob{}, transfer.ErrDataTransferExportQuota
	}
	return repository.GetJob(ctx, id)
}

func (repository *DataTransferRepository) MarkArtifactDeleted(
	ctx context.Context,
	id string,
	deletedAt string,
) error {
	if deletedAt == "" {
		deletedAt = timestamp()
	}
	result, err := repository.db.ExecContext(ctx,
		`UPDATE data_transfer_artifacts SET deleted_at=? WHERE id=?`, deletedAt, id)
	if err != nil {
		return fmt.Errorf("mark transfer artifact deleted: %w", err)
	}
	return requireDataTransferUpdate(result, "mark transfer artifact deleted")
}
