package transferfiles

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"railkeeper/backend/internal/transfer"
)

func TestRemoveExpiredExportRejectsPathsAndSymlinksOutsideExportDirectory(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)
	if _, err := store.ExportDirectory(); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "keep.csv")
	if err := os.WriteFile(outside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveExpiredExport("exports/../keep.csv"); !errors.Is(err, transfer.ErrDataTransferArtifactPath) {
		t.Fatalf("escaping export path: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "exports", "bad.csv")); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	if err := store.RemoveExpiredExport("exports/bad.csv"); !errors.Is(err, transfer.ErrDataTransferArtifactPath) {
		t.Fatalf("symlinked export: %v", err)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "keep" {
		t.Fatalf("outside file changed: %q, %v", data, err)
	}
}

func TestRemoveExpiredExportRejectsLinkAsExportRoot(t *testing.T) {
	outside := t.TempDir()
	path := filepath.Join(outside, "keep.csv")
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "exports")); err != nil {
		t.Skipf("symlinks not available: %v", err)
	}
	if err := New(dir).RemoveExpiredExport("exports/keep.csv"); !errors.Is(err, transfer.ErrDataTransferArtifactPath) {
		t.Fatalf("symlinked export directory: %v", err)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "keep" {
		t.Fatalf("outside file changed: %q, %v", content, err)
	}
}
