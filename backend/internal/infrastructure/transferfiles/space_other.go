//go:build !linux && !darwin && !windows

package transferfiles

import "math"

func availableExportDiskBytes(string) (uint64, error) { return math.MaxUint64, nil }
