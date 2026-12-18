package api

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"

	"railkeeper/backend/internal/application"
)

func TestLoginRejectsInvalidRequestBeforeCreatingSession(t *testing.T) {
	db := testRouterDB(t)
	router := NewRouter(Config{AuthService: application.NewAuthService(db)})
	for _, test := range []struct {
		name        string
		change      func(*http.Request)
		status      int
		problemCode string
	}{
		{"plain text", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415, "unsupported_media_type"},
		{"missing content type", func(r *http.Request) { r.Header.Del("Content-Type") }, 415, "unsupported_media_type"},
		{"duplicate content type", func(r *http.Request) { r.Header.Add("Content-Type", "application/json") }, 415, "unsupported_media_type"},
		{"foreign origin", func(r *http.Request) { r.Header.Set("Origin", "http://other.example.test") }, 403, "invalid_origin"},
		{"foreign port", func(r *http.Request) { r.Header.Set("Origin", "http://railkeeper.example.test:8080") }, 403, "invalid_origin"},
		{"opaque origin", func(r *http.Request) { r.Header.Set("Origin", "null") }, 403, "invalid_origin"},
		{"origin with path", func(r *http.Request) { r.Header.Set("Origin", "http://railkeeper.example.test/path") }, 403, "invalid_origin"},
		{"duplicate origin", func(r *http.Request) { r.Header.Add("Origin", "http://railkeeper.example.test") }, 403, "invalid_origin"},
		{"cross-site metadata", func(r *http.Request) {
			r.Header.Del("Origin")
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}, 403, "invalid_origin"},
		{"same-site metadata", func(r *http.Request) {
			r.Header.Del("Origin")
			r.Header.Set("Sec-Fetch-Site", "same-site")
		}, 403, "invalid_origin"},
		{"forwarding from untrusted peer", func(r *http.Request) {
			r.Header.Set("Origin", "https://railkeeper.example.test")
			r.Header.Set("X-Forwarded-Proto", "https")
		}, 403, "invalid_origin"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := newJSONLoginRequest("http://railkeeper.example.test/api/v1/auth/login", strings.NewReader("{}"))
			request.Header.Set("Origin", "http://railkeeper.example.test")
			test.change(request)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			assertProblem(t, response, test.status, test.problemCode)
			if response.Header().Get("Set-Cookie") != "" {
				t.Fatal("rejected login set a cookie")
			}
		})
	}
	var sessions int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("rejected login created a session: count=%d, error=%v", sessions, err)
	}
}

func TestLoginWorksOnLoopbackAndBehindTLSReverseProxy(t *testing.T) {
	db := testRouterDB(t)
	credentials := application.LoginInput{Username: "operator", Password: "synthetic-login-test-password"}
	if err := application.NewSetupService(db).CreateAdmin(t.Context(), application.CreateAdminInput{
		Username: credentials.Username, Password: credentials.Password, Email: "operator@example.test",
	}); err != nil {
		t.Fatal(err)
	}
	baseConfig := Config{AuthService: application.NewAuthService(db)}
	t.Run("direct loopback HTTP", func(t *testing.T) {
		config := baseConfig
		config.PublicURL = "https://railkeeper.example.test"
		server := httptest.NewServer(NewRouter(config))
		t.Cleanup(server.Close)
		assertBrowserLogin(t, server.Client(), server.URL, credentials, false)
	})
	for _, test := range []struct {
		name                                 string
		publicURL, trustedProxy, rewriteHost bool
	}{
		{name: "public URL with preserved host", publicURL: true},
		{name: "public URL through trusted proxy with rewritten host", publicURL: true, trustedProxy: true, rewriteHost: true},
		{name: "trusted forwarding with preserved host", trustedProxy: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			edge := httptest.NewUnstartedServer(nil)
			t.Cleanup(edge.Close)
			config := baseConfig
			config.CookieSecure = true
			if test.publicURL {
				config.PublicURL = "https://" + edge.Listener.Addr().String()
			}
			if test.trustedProxy {
				config.TrustedProxyCIDRs = []string{"127.0.0.1/32"}
			}
			upstream := httptest.NewServer(NewRouter(config))
			t.Cleanup(upstream.Close)
			target, err := url.Parse(upstream.URL)
			if err != nil {
				t.Fatal(err)
			}
			edge.Config.Handler = &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
				r.SetURL(target)
				if !test.rewriteHost {
					r.Out.Host = r.In.Host
				}
				r.SetXForwarded()
			}}
			edge.StartTLS()

			foreign, err := http.NewRequestWithContext(t.Context(), http.MethodPost, edge.URL+"/api/v1/auth/login", strings.NewReader("{}"))
			if err != nil {
				t.Fatal(err)
			}
			foreign.Header.Set("Content-Type", "application/json")
			foreign.Header.Set("Origin", "https://other.example.test")
			rejected, err := edge.Client().Do(foreign)
			if err != nil {
				t.Fatal(err)
			}
			_ = rejected.Body.Close()
			if rejected.StatusCode != http.StatusForbidden || len(rejected.Cookies()) != 0 {
				t.Fatalf("proxy permitted foreign origin: status=%d", rejected.StatusCode)
			}
			assertBrowserLogin(t, edge.Client(), edge.URL, credentials, true)
		})
	}
}

func assertBrowserLogin(t *testing.T, client *http.Client, origin string, credentials application.LoginInput, secure bool) {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client.Jar = jar
	body, err := json.Marshal(credentials)
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, origin+"/api/v1/auth/login", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json; charset=utf-8")
	request.Header.Set("Origin", origin)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d", response.StatusCode)
	}
	var sessionCookie *http.Cookie
	for _, cookie := range response.Cookies() {
		if cookie.Name == "rk_session" {
			sessionCookie = cookie
		}
	}
	if sessionCookie == nil || sessionCookie.Secure != secure || !sessionCookie.HttpOnly {
		t.Fatal("session cookie missing or has incompatible attributes")
	}

	session, err := client.Get(origin + "/api/v1/auth/session")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Body.Close() }()
	var view application.SessionView
	if err := json.NewDecoder(session.Body).Decode(&view); err != nil || session.StatusCode != http.StatusOK || view.Username != credentials.Username {
		t.Fatalf("session was not usable: status=%d, error=%v", session.StatusCode, err)
	}
}
