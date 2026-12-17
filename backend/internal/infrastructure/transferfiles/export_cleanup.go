package transferfiles

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"railkeeper/backend/internal/transfer"
)

var managedExportName = regexp.MustCompile(`^(?:\.railkeeper-export-[0-9]+\.tmp|railkeeper-[0-9a-f]{32}-[0-9a-f]{32}\.(?:json|csv))$`)

func (s *Store) RemoveExpiredExport(relativePath string) error {
	name, ok := strings.CutPrefix(relativePath, "exports/")
	if !ok || !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\") {
		return transfer.ErrDataTransferArtifactPath
	}
	root, err := s.openExportRoot()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return transfer.ErrDataTransferArtifactPath
	}
	err = root.Remove(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *Store) RemoveOrphanExports(
	ctx context.Context, cutoff time.Time, hasArtifact func(context.Context, string) (bool, error),
) error {
	root, err := s.openExportRoot()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	directory, err := root.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = directory.Close() }()
	var failures error
	for {
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}
		entries, err := directory.ReadDir(100)
		if err != nil && !errors.Is(err, io.EOF) {
			return errors.Join(failures, err)
		}
		for _, entry := range entries {
			if err := removeOrphanExport(ctx, root, entry.Name(), cutoff, hasArtifact); err != nil {
				failures = errors.Join(failures, err)
			}
		}
		if errors.Is(err, io.EOF) {
			return failures
		}
	}
}

func removeOrphanExport(ctx context.Context, root *os.Root, name string, cutoff time.Time,
	hasArtifact func(context.Context, string) (bool, error),
) error {
	if !managedExportName.MatchString(name) {
		return nil
	}
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.ModTime().After(cutoff) {
		return nil
	}
	exists, err := hasArtifact(ctx, "exports/"+name)
	if err != nil || exists {
		return err
	}
	err = root.Remove(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *Store) openExportRoot() (*os.Root, error) {
	directory, err := resolveDataTransferArtifactPath(s.dataDir, "exports")
	if err != nil {
		return nil, err
	}
	before, err := os.Lstat(directory)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() {
		return nil, transfer.ErrDataTransferArtifactPath
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	// The opened root must still refer to the directory inspected without following links.
	opened, err := root.Stat(".")
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	if !os.SameFile(before, opened) {
		_ = root.Close()
		return nil, transfer.ErrDataTransferArtifactPath
	}
	return root, nil
}
