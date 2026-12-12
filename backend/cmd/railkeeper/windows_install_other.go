//go:build !windows

package main

import (
	"errors"

	"railkeeper/backend/internal/startup"
)

func prepareWindowsRuntime(*startup.RuntimeConfig, string) (func(), func() error, error) {
	return nil, nil, nil
}

func runWindowsMaintenance([]string) error {
	return errors.New("RailKeeper Windows maintenance is only available on Windows")
}
