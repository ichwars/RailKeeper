package main

import (
	"context"
	"testing"
	"time"
)

type exportCleanupProbe struct {
	started chan struct{}
	stopped chan struct{}
}

func (p exportCleanupProbe) CleanupExports(ctx context.Context) error {
	close(p.started)
	<-ctx.Done()
	close(p.stopped)
	return ctx.Err()
}

func TestExportCleanupRunsAtStartupAndStopsBeforeShutdownReturns(t *testing.T) {
	probe := exportCleanupProbe{started: make(chan struct{}), stopped: make(chan struct{})}
	stop := startExportCleanup(t.Context(), nil, probe)
	defer stop()
	select {
	case <-probe.started:
	case <-time.After(5 * time.Second):
		t.Fatal("startup cleanup did not run")
	}
	stop()
	select {
	case <-probe.stopped:
	default:
		t.Fatal("cleanup still running after shutdown")
	}
}
