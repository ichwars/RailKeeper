package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"railkeeper/backend/internal/application"
)

func TestPasswordResetLimitsConcurrentEmailByAccountUntilExpiry(t *testing.T) {
	db := testRouterDB(t)
	setup := application.NewSetupService(db)
	if err := setup.CreateAdmin(t.Context(), application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "synthetic-initial-password",
	}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	auth := application.NewAuthService(db, application.WithAuthClock(func() time.Time { return now }))
	mailer := &capturePasswordResetMailer{}
	router := NewRouter(Config{
		SetupService:        setup,
		AuthService:         auth,
		RateLimitService:    application.NewRateLimitService(db),
		PasswordResetMailer: mailer,
		PublicURL:           "https://railkeeper.example.test",
	})
	send := func(host int, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password-reset", strings.NewReader(body))
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:12345", host)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	unknown := send(1, `{"email":"unknown@example.test"}`)
	assertStatus(t, unknown, http.StatusAccepted)
	waitForPasswordResetIdle(t, router)
	if mailer.calls != 0 {
		t.Fatal("an unknown account triggered reset email")
	}
	const body = `{"email":"admin@example.test"}`
	const callers = 8
	start := make(chan struct{})
	responses := make(chan *httptest.ResponseRecorder, callers)
	var workers sync.WaitGroup
	for i := range callers {
		workers.Go(func() {
			<-start
			responses <- send(i+2, body)
		})
	}
	close(start)
	workers.Wait()
	close(responses)
	for response := range responses {
		assertStatus(t, response, http.StatusAccepted)
		if response.Body.String() != unknown.Body.String() {
			t.Fatal("account state changed the public reset response")
		}
	}
	waitForPasswordResetIdle(t, router)
	if mailer.calls != 1 {
		t.Fatalf("concurrent requests sent %d reset emails, want 1", mailer.calls)
	}
	firstURL := mailer.resetURL
	expires, err := time.Parse(time.RFC3339, mailer.expiresAt)
	if err != nil {
		t.Fatal("reset link expiry is invalid")
	}
	now = expires.Add(-time.Second)
	assertStatus(t, send(20, body), http.StatusAccepted)
	waitForPasswordResetIdle(t, router)
	if mailer.calls != 1 {
		t.Fatal("request just before expiry sent another reset email")
	}
	now = expires
	assertStatus(t, send(21, body), http.StatusAccepted)
	waitForPasswordResetIdle(t, router)
	if mailer.calls != 2 || mailer.resetURL == firstURL {
		t.Fatal("request at expiry did not send a new reset link")
	}
}
