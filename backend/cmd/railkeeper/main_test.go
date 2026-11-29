package main

import (
	"net"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNewHTTPServerConfiguresConnectionTimeouts(t *testing.T) {
	server := newHTTPServer("127.0.0.1:8080", http.NewServeMux())
	if server.ReadHeaderTimeout != 5*time.Second || server.ReadTimeout != 15*time.Second ||
		server.WriteTimeout != 30*time.Second || server.IdleTimeout != 60*time.Second {
		t.Fatalf("unexpected HTTP server timeouts: %#v", server)
	}
}

func TestBugReportOptionsReadOnlyDedicatedEnvironmentVariables(t *testing.T) {
	values := map[string]string{
		"RAILKEEPER_GITHUB_ISSUE_TOKEN":               "issue-token",
		"RAILKEEPER_GITHUB_ISSUE_REPOSITORY":          "ichwars/RailKeeper",
		"RAILKEEPER_GITHUB_ASSET_TOKEN":               "asset-token",
		"RAILKEEPER_GITHUB_ASSET_REPOSITORY":          "ichwars/railkeeper-bug-assets",
		"RAILKEEPER_BUG_REPORT_CONTACT_AGE_RECIPIENT": "age1recipient",
		"RAILKEEPER_BUG_REPORT_LABELS":                " bug, source:in-app ,bug ",
		"RAILKEEPER_SMTP_PASSWORD":                    "must-not-be-used",
	}
	options := bugReportOptionsFromLookup(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	if options.IssueToken != "issue-token" || options.AssetToken != "asset-token" ||
		options.ContactAgeRecipient != "age1recipient" {
		t.Fatalf("unexpected options: %#v", options)
	}
	if !reflect.DeepEqual(options.Labels, []string{"bug", "source:in-app"}) {
		t.Fatalf("labels = %#v", options.Labels)
	}
}

func TestBrowserURLUsesLocalhostForWildcardAddress(t *testing.T) {
	got := browserURL("[::]:8080")
	if got != "http://127.0.0.1:8080" {
		t.Fatalf("browserURL() = %q, want localhost URL", got)
	}
}

func TestListenFallsBackToNextPortablePort(t *testing.T) {
	blocker, err := net.Listen("tcp", "127.0.0.1:18080")
	if err != nil {
		t.Skipf("test port unavailable: %v", err)
	}
	defer func() { _ = blocker.Close() }()

	listener, appURL, err := listen("127.0.0.1:18080", true)
	if err != nil {
		t.Fatalf("listen() returned error: %v", err)
	}
	defer func() { _ = listener.Close() }()

	if strings.Contains(appURL, ":18080") {
		t.Fatalf("listen() did not fall back, appURL = %q", appURL)
	}
	if !strings.HasPrefix(appURL, "http://127.0.0.1:") {
		t.Fatalf("listen() appURL = %q, want local URL", appURL)
	}
	if address, err := localSetupAddress(true, listener.Addr(), "", nil, ""); err != nil || "http://"+address != appURL {
		t.Fatalf("local setup address = %q, %v, want actual fallback address %q", address, err, appURL)
	}
}

func TestSetupWithoutCodeRequiresUnambiguousWindowsLoopback(t *testing.T) {
	tests := []struct {
		name, ip, publicURL, requireCode string
		windows                          bool
		proxies                          []string
		wantLocal, wantError             bool
	}{
		{name: "Windows IPv4", ip: "127.0.0.1", windows: true, wantLocal: true},
		{name: "Windows IPv6", ip: "::1", windows: true, wantLocal: true},
		{name: "matching public URL", ip: "127.0.0.1", windows: true, publicURL: "http://127.0.0.1:8080/", wantLocal: true},
		{name: "different port", ip: "127.0.0.1", windows: true, publicURL: "http://127.0.0.1:9080"},
		{name: "wildcard with loopback public URL", ip: "0.0.0.0", windows: true, publicURL: "http://127.0.0.1:8080"},
		{name: "IPv6 wildcard", ip: "::", windows: true},
		{name: "LAN", ip: "192.0.2.10", windows: true, requireCode: "false"},
		{name: "server mode", ip: "127.0.0.1"},
		{name: "public proxy URL", ip: "127.0.0.1", windows: true, publicURL: "https://railkeeper.example.test"},
		{name: "trusted proxy", ip: "127.0.0.1", windows: true, proxies: []string{"127.0.0.1/32"}},
		{name: "force code", ip: "127.0.0.1", windows: true, requireCode: "true"},
		{name: "mistyped force setting", ip: "127.0.0.1", windows: true, requireCode: "treu", wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bound := &net.TCPAddr{IP: net.ParseIP(test.ip), Port: 8080}
			address, err := localSetupAddress(test.windows, bound, test.publicURL, test.proxies, test.requireCode)
			want := ""
			if test.wantLocal {
				want = bound.String()
			}
			if address != want || (err != nil) != test.wantError {
				t.Fatalf("local setup address = %q, %v, want %q, error=%t", address, err, want, test.wantError)
			}
		})
	}
}

func TestAddressIsLoopback(t *testing.T) {
	tests := []struct {
		name string
		addr net.Addr
		want bool
	}{
		{name: "IPv4 loopback", addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}, want: true},
		{name: "IPv6 loopback", addr: &net.TCPAddr{IP: net.ParseIP("::1"), Port: 8080}, want: true},
		{name: "IPv4 wildcard", addr: &net.TCPAddr{IP: net.IPv4zero, Port: 8080}, want: false},
		{name: "network address", addr: &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 8080}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := addressIsLoopback(test.addr); got != test.want {
				t.Fatalf("addressIsLoopback(%s) = %t, want %t", test.addr, got, test.want)
			}
		})
	}
}
