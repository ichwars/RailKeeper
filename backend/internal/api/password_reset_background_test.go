package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"railkeeper/backend/internal/application"
)

func waitForPasswordResetIdle(t *testing.T, router *Router) {
	t.Helper()
	queue := router.passwordResets
	queue.mu.Lock()
	done := queue.done
	queue.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("password reset worker did not finish")
		}
	}
}

type blockedPasswordResetMailer struct {
	started chan context.Context
	stopped chan struct{}
}

func (m blockedPasswordResetMailer) SendPasswordReset(ctx context.Context, _, _, _ string) error {
	m.started <- ctx
	<-ctx.Done()
	close(m.stopped)
	return ctx.Err()
}

func submitPasswordResetTestRequest(t *testing.T, router http.Handler, email string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/auth/password-reset",
		strings.NewReader(`{"email":"`+email+`"}`))
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		router.ServeHTTP(response, request)
		cancel()
		close(done)
	}()
	select {
	case <-done:
		return response
	case <-time.After(5 * time.Second):
		t.Fatal("password reset confirmation waited for background work")
		return nil
	}
}

func TestPasswordResetAcknowledgesWhileMailBlockedAndQueueFull(t *testing.T) {
	f := newContractFixture(t)
	mailer := blockedPasswordResetMailer{started: make(chan context.Context, 1), stopped: make(chan struct{})}
	f.config.PasswordResetMailer = mailer
	f.config.PublicURL = "https://railkeeper.example.test"
	router := NewRouter(f.config)
	t.Cleanup(router.StopPasswordResets)

	known := submitPasswordResetTestRequest(t, router, "admin@example.test")
	assertStatus(t, known, http.StatusAccepted)
	select {
	case ctx := <-mailer.started:
		if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil {
			t.Fatal("SMTP work requires a bounded context independent of the completed request")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reset mail did not start")
	}
	unknown := submitPasswordResetTestRequest(t, router, "unknown@example.test")
	assertStatus(t, unknown, http.StatusAccepted)
	for range passwordResetQueueCapacity {
		router.passwordResets.enqueue(application.PasswordResetRequestInput{Email: "queued@example.test"})
	}
	full := submitPasswordResetTestRequest(t, router, "another@example.test")
	assertStatus(t, full, http.StatusAccepted)
	if got := len(router.passwordResets.pending); got != passwordResetQueueCapacity {
		t.Fatalf("blocked worker queue held %d requests, want %d", got, passwordResetQueueCapacity)
	}
	if known.Body.String() != unknown.Body.String() || known.Body.String() != full.Body.String() {
		t.Fatal("public reset acknowledgement changed with account or queue state")
	}

	router.StopPasswordResets()
	select {
	case <-mailer.stopped:
	default:
		t.Fatal("shutdown did not cancel blocked mail delivery")
	}
	if len(router.passwordResets.pending) != 0 {
		t.Fatal("shutdown retained unprocessed reset requests")
	}
}

func TestPasswordResetAcknowledgesBeforeAccountStorageIsAvailable(t *testing.T) {
	f := newContractFixture(t)
	conn, err := f.db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	router := NewRouter(f.config)
	t.Cleanup(router.StopPasswordResets)

	response := submitPasswordResetTestRequest(t, router, "admin@example.test")
	assertStatus(t, response, http.StatusAccepted)
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	waitForPasswordResetIdle(t, router)
}
