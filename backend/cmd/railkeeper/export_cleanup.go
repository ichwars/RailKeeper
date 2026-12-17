package main

import (
	"context"
	"log/slog"
	"time"
)

type exportCleaner interface {
	CleanupExports(context.Context) error
}

func startExportCleanup(parent context.Context, logger *slog.Logger, cleaner exportCleaner) func() {
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for {
			cleanupCtx, stop := context.WithTimeout(ctx, 30*time.Second)
			err := cleaner.CleanupExports(cleanupCtx)
			stop()
			if err != nil && ctx.Err() == nil && logger != nil {
				logger.Warn("export cleanup did not complete", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}
