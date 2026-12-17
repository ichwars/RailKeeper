package infrastructure_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/infrastructure"
	"railkeeper/backend/internal/transfer"
)

func TestDataTransferExportJobQuotasAreAtomicAndApplyToRetries(t *testing.T) {
	db := testDB(t)
	repo := infrastructure.NewDataTransferRepository(db)
	service := application.NewDataTransferService(repo, t.TempDir())
	history := newExportLimitTestJob(t, repo, "owner")
	history.State = transfer.TransferJobFailed
	if _, err := repo.UpdateJob(t.Context(), history); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < transfer.MaxExportJobsPerOwner-1; i++ {
		newExportLimitTestJob(t, repo, "owner")
	}

	results := make(chan error, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Go(func() {
			_, err := service.RetryJob(t.Context(), history.ID, "owner")
			results <- err
		})
	}
	group.Wait()
	close(results)
	count := 0
	for err := range results {
		if err == nil {
			count++
		} else if !errors.Is(err, transfer.ErrDataTransferExportQuota) {
			t.Fatal(err)
		}
	}
	if count != 1 {
		t.Fatalf("concurrent retries created %d jobs, want 1", count)
	}
	newExportLimitTestJob(t, repo, "other")
	for i := transfer.MaxExportJobsPerOwner + 1; i < transfer.MaxExportJobs; i++ {
		newExportLimitTestJob(t, repo, fmt.Sprintf("owner-%d", i))
	}
	_, err := service.RetryJob(t.Context(), history.ID, "other")
	if !errors.Is(err, transfer.ErrDataTransferExportQuota) {
		t.Fatalf("global job quota: %v", err)
	}
	if _, err := repo.CreateJob(t.Context(), transfer.DataTransferJob{
		Direction: transfer.TransferImport, Format: transfer.TransferJSON, State: transfer.TransferJobDraft,
	}); err != nil {
		t.Fatalf("export quota blocked import: %v", err)
	}
}

func TestDataTransferExportClaimReservesOwnerAndGlobalCapacity(t *testing.T) {
	db := testDB(t)
	repo := infrastructure.NewDataTransferRepository(db)
	first := newExportLimitTestJob(t, repo, "owner")
	second := newExportLimitTestJob(t, repo, "owner")
	other := newExportLimitTestJob(t, repo, "other")
	thirdOwner := newExportLimitTestJob(t, repo, "third")
	claim := func(job transfer.DataTransferJob, want error) {
		t.Helper()
		if _, err := repo.ClaimExportJob(t.Context(), job.ID); !errors.Is(err, want) {
			t.Fatalf("claim %s: %v, want %v", job.ID, err, want)
		}
	}
	claim(first, nil)
	claim(second, transfer.ErrDataTransferExportQuota)
	claim(other, nil)
	claim(thirdOwner, transfer.ErrDataTransferExportQuota)

	for _, job := range []transfer.DataTransferJob{first, other} {
		job.State = transfer.TransferJobCompleted
		if _, err := repo.UpdateJob(t.Context(), job); err != nil {
			t.Fatal(err)
		}
	}
	recorded, err := repo.CreateArtifact(t.Context(), transfer.DataTransferArtifact{
		JobID: first.ID, RelativePath: "exports/existing.csv",
		SizeBytes: transfer.MaxExportBytesPerOwner - transfer.MaxExportBytes + 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	claim(second, transfer.ErrDataTransferExportQuota)
	claim(thirdOwner, nil)
	globalLedger, err := repo.CreateArtifact(t.Context(), transfer.DataTransferArtifact{
		JobID: other.ID, RelativePath: "exports/legacy.csv",
		SizeBytes: transfer.MaxStoredExportBytes - recorded.SizeBytes - 2*transfer.MaxExportBytes + 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	fourthOwner := newExportLimitTestJob(t, repo, "fourth")
	claim(fourthOwner, transfer.ErrDataTransferExportQuota)
	if err := repo.MarkArtifactDeleted(t.Context(), globalLedger.ID, ""); err != nil {
		t.Fatal(err)
	}
	claim(fourthOwner, nil)
}

func TestDataTransferExportSnapshotCountsNestedRows(t *testing.T) {
	db := testDB(t)
	repo := infrastructure.NewDataTransferRepository(db)
	if _, err := db.Exec(`INSERT INTO exhibition_lists (id, designation, list_date, created_at, updated_at) VALUES ('event','Show','2026-01-01','2026-01-01','2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n < ?)
INSERT INTO exhibition_entries (id, list_id, owner, locomotive_name, created_at, updated_at)
SELECT printf('entry-%d', n), 'event', 'Fixture', 'Test', '2026-01-01', '2026-01-01' FROM seq
`, transfer.MaxExportRecords); err != nil {
		t.Fatal(err)
	}
	service := application.NewDataTransferService(repo, t.TempDir())
	job, err := repo.CreateJob(t.Context(), transfer.DataTransferJob{
		Direction: transfer.TransferExport, Format: transfer.TransferJSON, State: transfer.TransferJobDraft,
		Areas: []transfer.TransferArea{transfer.TransferExhibitionLists}, CreatedByUserID: "messe",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteExport(t.Context(), job.ID, job.CreatedByUserID, transfer.TransferExhibitionLists); !errors.Is(err, transfer.ErrDataTransferExportTooLarge) {
		t.Fatalf("oversized snapshot: %v", err)
	}
	persisted, err := repo.GetJob(t.Context(), job.ID)
	if err != nil || persisted.State != transfer.TransferJobFailed {
		t.Fatalf("oversized job state %q: %v", persisted.State, err)
	}
	artifacts, err := repo.ListArtifacts(t.Context())
	if err != nil || len(artifacts) != 0 {
		t.Fatalf("oversized job wrote artifacts: %#v, %v", artifacts, err)
	}
}

func TestDataTransferExportCleanupExpiresJobsFilesAndOnlyManagedOrphans(t *testing.T) {
	db := testDB(t)
	repo := infrastructure.NewDataTransferRepository(db)
	dir := t.TempDir()
	service := application.NewDataTransferService(repo, dir)
	expired := newExportLimitTestJob(t, repo, "owner")
	result, err := service.ExecuteExport(t.Context(), expired.ID, expired.CreatedByUserID)
	if err != nil {
		t.Fatal(err)
	}
	stale := newExportLimitTestJob(t, repo, "owner")
	current := newExportLimitTestJob(t, repo, "other")
	currentResult, err := service.ExecuteExport(t.Context(), current.ID, current.CreatedByUserID)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-transfer.ExportRetention - time.Hour)
	if _, err := db.Exec(`UPDATE data_transfer_jobs SET updated_at=? WHERE id=?`, old.UTC().Format(time.RFC3339), expired.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE data_transfer_jobs SET state='running',updated_at=? WHERE id=?`,
		time.Now().Add(-2*time.Hour).UTC().Format(time.RFC3339), stale.ID); err != nil {
		t.Fatal(err)
	}
	imported, err := repo.CreateJob(t.Context(), transfer.DataTransferJob{
		Direction: transfer.TransferImport, Format: transfer.TransferJSON, State: transfer.TransferJobDraft,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE data_transfer_jobs SET updated_at=? WHERE id=?`, old.UTC().Format(time.RFC3339), imported.ID); err != nil {
		t.Fatal(err)
	}
	orphans := []string{".railkeeper-export-1234.tmp", "railkeeper-" + strings.Repeat("a", 32) + "-" + strings.Repeat("b", 32) + ".csv"}
	for _, name := range append(append([]string{}, orphans...), "manual.csv") {
		path := filepath.Join(dir, "exports", name)
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	currentFile := filepath.Join(dir, filepath.FromSlash(currentResult.Artifact.RelativePath))
	if err := os.Chtimes(currentFile, old, old); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := service.CleanupExports(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{expired.ID, stale.ID} {
		if _, err := repo.GetJob(t.Context(), id); !errors.Is(err, transfer.ErrDataTransferNotFound) {
			t.Fatalf("expired job still present: %v", err)
		}
	}
	if _, err := repo.GetArtifact(t.Context(), result.Artifact.ID); !errors.Is(err, transfer.ErrDataTransferNotFound) {
		t.Fatalf("expired artifact row still present: %v", err)
	}
	if _, err := repo.GetJob(t.Context(), imported.ID); err != nil {
		t.Fatalf("import job removed: %v", err)
	}
	for _, path := range append(orphans, filepath.Base(result.Artifact.RelativePath)) {
		if _, err := os.Stat(filepath.Join(dir, "exports", path)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expired file %q still present: %v", path, err)
		}
	}
	for _, path := range []string{currentFile, filepath.Join(dir, "exports", "manual.csv")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("retained file missing: %v", err)
		}
	}
}

func newExportLimitTestJob(t *testing.T, repo *infrastructure.DataTransferRepository, owner string) transfer.DataTransferJob {
	t.Helper()
	job, err := repo.CreateJob(t.Context(), transfer.DataTransferJob{
		Direction: transfer.TransferExport, Format: transfer.TransferCSV, State: transfer.TransferJobDraft,
		Areas: []transfer.TransferArea{transfer.TransferVehicles}, CreatedByUserID: owner,
	})
	if err != nil {
		t.Fatal(err)
	}
	return job
}
