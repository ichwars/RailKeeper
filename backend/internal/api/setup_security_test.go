package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/startup"
)

func TestSetupDoesNotExposeCodeAndRequiresItsAuthorization(t *testing.T) {
	db := testRouterDB(t)
	setup := application.NewSetupService(db)
	const code = "synthetic-local-setup-code-for-test"
	if _, err := setup.PrepareAuthorization(t.Context(), code); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Config{SetupService: setup})
	status := httptest.NewRecorder()
	router.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/api/v1/setup/status", nil))
	var state map[string]any
	if err := json.Unmarshal(status.Body.Bytes(), &state); err != nil || len(state) != 3 ||
		state["setupRequired"] != true || state["cookieSecure"] != false || state["setupCodeRequired"] != true {
		t.Fatalf("unexpected public setup status: %v", err)
	}
	for _, attempt := range []string{"", code} {
		body, err := json.Marshal(map[string]string{"username": "admin", "email": "admin@example.test",
			"password": "very-secure-password", "setupCode": attempt})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/setup/admin", strings.NewReader(string(body))))
		want := http.StatusForbidden
		if attempt == code {
			want = http.StatusCreated
		}
		if response.Code != want || strings.Contains(response.Body.String(), code) {
			t.Fatalf("setup status=%d want=%d or authorization leaked", response.Code, want)
		}
	}
}

func TestLocalSetupRejectsUntrustedRequestsAndOnlyCreatesTheFirstAdmin(t *testing.T) {
	const address = "127.0.0.1:18080"
	router := NewRouter(Config{
		SetupService: application.NewSetupService(testRouterDB(t)), LocalSetupAddress: address,
	})
	status := httptest.NewRecorder()
	router.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "http://"+address+"/api/v1/setup/status", nil))
	var state map[string]bool
	if err := json.Unmarshal(status.Body.Bytes(), &state); err != nil || !state["setupRequired"] ||
		!strings.Contains(status.Body.String(), `"setupCodeRequired":false`) {
		t.Fatalf("unexpected local setup status: %d %s", status.Code, status.Body.String())
	}
	run := func(mutate func(*http.Request), want int, code string) {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "http://"+address+"/api/v1/setup/admin",
			strings.NewReader(`{"username":"admin","email":"admin@example.test","password":"very-secure-password"}`))
		request.RemoteAddr = "127.0.0.1:20501"
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", "http://"+address)
		mutate(request)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != want || !strings.Contains(response.Body.String(), code) {
			t.Fatalf("setup status=%d, want %d (%s): %s", response.Code, want, code, response.Body.String())
		}
	}
	for _, test := range []struct {
		name   string
		mutate func(*http.Request)
	}{
		{"remote TCP peer", func(r *http.Request) { r.RemoteAddr = "192.0.2.10:20501" }},
		{"foreign host", func(r *http.Request) { r.Host = "railkeeper.example.test:18080" }},
		{"foreign origin", func(r *http.Request) { r.Header.Set("Origin", "https://railkeeper.example.test") }},
		{"another loopback port", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:18081") }},
		{"missing origin", func(r *http.Request) { r.Header.Del("Origin") }},
		{"opaque origin", func(r *http.Request) { r.Header.Set("Origin", "null") }},
		{"duplicate origin", func(r *http.Request) { r.Header.Add("Origin", "http://"+address) }},
		{"forwarded header", func(r *http.Request) { r.Header.Set("Forwarded", "for=127.0.0.1") }},
		{"proxy header", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "127.0.0.1") }},
		{"non-JSON media type", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }},
	} {
		t.Run(test.name, func(t *testing.T) { run(test.mutate, http.StatusForbidden, "local_setup_only") })
	}
	run(func(r *http.Request) {
		r.Host = "localhost:18080"
		r.Header.Set("Origin", "http://localhost:18080")
	}, http.StatusCreated, "created")
	run(func(*http.Request) {}, http.StatusConflict, "already_setup")
}

func TestDirectLocalSetupAuthorityForIPv6AndDefaultHTTPPort(t *testing.T) {
	for _, test := range []struct{ bound, address, peer string }{
		{"[::1]:8080", "http://[::1]:8080", "[::1]:20000"},
		{"[::1]:80", "http://[::1]", "[::1]:20000"},
		{"127.0.0.1:80", "http://localhost:80", "127.0.0.1:20000"},
	} {
		t.Run(test.address, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, test.address+"/api/v1/setup/admin", nil)
			r.RemoteAddr = test.peer
			r.Header.Set("Content-Type", "application/json; charset=utf-8")
			r.Header.Set("Origin", strings.TrimSuffix(test.address, ":80"))
			if !permitsLocalSetup(r, test.bound) {
				t.Fatalf("legitimate same-origin request to %s rejected", test.bound)
			}
		})
	}
}

func TestConfiguredCookieSecurityControlsActualSessionCookie(t *testing.T) {
	for _, test := range []struct {
		mode, url string
		secure    bool
	}{
		{"auto", "", false}, {"auto", "http://127.0.0.1:8080", false},
		{"auto", "https://railkeeper.example.test", true},
		{"true", "http://127.0.0.1:8080", true}, {"false", "https://railkeeper.example.test", false},
	} {
		t.Run(test.mode+"/"+test.url, func(t *testing.T) {
			db := testRouterDB(t)
			if err := application.NewSetupService(db).CreateAdmin(t.Context(), application.CreateAdminInput{
				Username: "admin", Email: "admin@example.test", Password: "very-secure-password",
			}); err != nil {
				t.Fatal(err)
			}
			secure, err := startup.ResolveCookieSecurity(test.mode, test.url)
			if err != nil {
				t.Fatal(err)
			}
			router := NewRouter(Config{AuthService: application.NewAuthService(db), CookieSecure: secure})
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(
				`{"username":"admin","password":"very-secure-password"}`))
			request.Header.Set("X-Forwarded-Proto", "https")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("login status=%d", response.Code)
			}
			cookies := response.Result().Cookies()
			if len(cookies) != 3 {
				t.Fatal("login must set session, CSRF and browser-proof cookies")
			}
			for _, cookie := range cookies {
				if (cookie.Name != "rk_session" && cookie.Name != "rk_csrf" && cookie.Name != loginOriginCookieName("admin")) || cookie.Secure != test.secure ||
					cookie.HttpOnly != (cookie.Name != "rk_csrf") || cookie.SameSite != http.SameSiteLaxMode {
					t.Fatal("actual cookie attributes do not match the configured policy")
				}
			}
		})
	}
}
