package transferfiles

import (
	"fmt"

	"railkeeper/backend/internal/transfer"
)

// Preserve room for SQLite and reserve enough for every concurrent export.
const requiredExportDiskBytes = 64*1024*1024 + transfer.MaxActiveExports*transfer.MaxExportBytes

func (s *Store) CheckExportSpace() error {
	_, err := s.exportDirectoryWithSpace()
	return err
}

func (s *Store) exportDirectoryWithSpace() (string, error) {
	directory, err := s.ExportDirectory()
	if err != nil {
		return "", err
	}
	free, err := availableExportDiskBytes(directory)
	if err != nil {
		return "", fmt.Errorf("check export disk space: %w", err)
	}
	if free < requiredExportDiskBytes {
		return "", transfer.ErrDataTransferExportSpace
	}
	return directory, nil
}
