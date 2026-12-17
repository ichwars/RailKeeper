package application

import (
	"context"
	"net"
	"sync"
	"time"

	"railkeeper/backend/internal/digitaltarget"
	ecospkg "railkeeper/backend/internal/ecos"
)

const (
	defaultECoSPort           = ecospkg.DefaultPort
	eCoSLiveIdleTimeout       = 20 * time.Minute
	eCoSLiveReadDeadline      = 750 * time.Millisecond
	eCoSLocomotiveListCommand = "queryObjects(10, addr, name, protocol)"
)

type ECoSService struct {
	timeout                  time.Duration
	client                   ecospkg.Client
	backupMu                 sync.RWMutex
	backupDataDir            string
	storedWebFactory         func(context.Context, string) (storedECoSWeb, error)
	liveMu                   sync.Mutex
	liveWorkers              sync.WaitGroup
	liveCancel               context.CancelFunc
	liveDone                 chan struct{}
	liveStatus               ECoSLiveStatus
	livePulse                time.Time
	liveCount                int
	liveGeneration           uint64
	liveInterruptionNotified bool
	liveOnInterrupted        func()
}

type ECoSServiceOption func(*ECoSService)

func WithECoSTargets(targets digitaltarget.Allowlist) ECoSServiceOption {
	return func(service *ECoSService) { service.client.Targets = targets }
}

// WithECoSDialContext supplies the trusted socket boundary after ECoS target validation.
func WithECoSDialContext(dial func(context.Context, string, string) (net.Conn, error)) ECoSServiceOption {
	return func(service *ECoSService) { service.client.DialContext = dial }
}

func NewECoSService(options ...ECoSServiceOption) *ECoSService {
	timeout := 8 * time.Second
	service := &ECoSService{
		timeout: timeout,
		client:  ecospkg.NewClient(timeout),
		liveStatus: ECoSLiveStatus{
			Provider:  "ecos",
			State:     ECoSLiveStopped,
			Diagnosis: ECoSLiveDiagnosis{ConnectionState: ECoSLiveStopped, Passive: true},
			Message:   "Keine ECoS-Live-Verbindung aktiv.",
		},
	}
	for _, apply := range options {
		apply(service)
	}
	return service
}
