package safefetch

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

var errDialStopped = errors.New("dial stopped by test")

type staticResolver struct {
	addrs []net.IPAddr
	err   error
}

func (r staticResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return r.addrs, r.err
}

type captureDialer struct {
	network string
	address string
}

func (d *captureDialer) DialContext(_ context.Context, network, address string) (net.Conn, error) {
	d.network = network
	d.address = address
	return nil, errDialStopped
}

func TestHTTPClientRejectsHostnameResolvingToPrivateAddress(t *testing.T) {
	dialer := &captureDialer{}
	client := NewHTTPClient(t.Context(), Options{
		Timeout:  time.Second,
		Resolver: staticResolver{addrs: []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}},
		Dialer:   dialer,
	})

	resp, err := client.Get("http://example.test/manual.pdf")
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}
	if !errors.Is(err, ErrPrivateAddress) {
		t.Fatalf("expected private address error, got %v", err)
	}
	if dialer.address != "" {
		t.Fatalf("private address should not be dialed, got %s", dialer.address)
	}
}

func TestHTTPClientDialsValidatedResolvedIP(t *testing.T) {
	dialer := &captureDialer{}
	client := NewHTTPClient(t.Context(), Options{
		Timeout:  time.Second,
		Resolver: staticResolver{addrs: []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}},
		Dialer:   dialer,
	})

	resp, err := client.Get("http://example.test/manual.pdf")
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}
	if !errors.Is(err, errDialStopped) {
		t.Fatalf("expected test dialer error, got %v", err)
	}
	if dialer.network != "tcp" || dialer.address != "93.184.216.34:80" {
		t.Fatalf("expected validated IP dial, got network=%q address=%q", dialer.network, dialer.address)
	}
}

func TestHTTPClientIgnoresEnvironmentProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://proxy.example.test:8080")
	t.Setenv("HTTPS_PROXY", "http://proxy.example.test:8080")
	t.Setenv("NO_PROXY", "")
	for _, scheme := range []string{"http", "https"} {
		t.Run(scheme, func(t *testing.T) {
			dialer := &captureDialer{}
			client := NewHTTPClient(t.Context(), Options{
				Resolver: staticResolver{addrs: []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}},
				Dialer:   dialer,
			})
			if client.Transport.(publicURLTransport).base.(*http.Transport).Proxy != nil {
				t.Fatal("public fetch transport retained a proxy callback")
			}
			port := "80"
			if scheme == "https" {
				port = "443"
			}
			response, err := client.Get(scheme + "://example.test/manual.pdf")
			if response != nil {
				_ = response.Body.Close()
			}
			if !errors.Is(err, errDialStopped) || dialer.address != "93.184.216.34:"+port {
				t.Fatalf("direct destination = %q, err = %v", dialer.address, err)
			}
		})
	}
}

func TestHTTPClientRejectsSharedAddressSpace(t *testing.T) {
	for _, test := range []struct {
		name, host string
		resolved   []net.IPAddr
	}{
		{name: "literal", host: "100.64.0.1"},
		{name: "mapped", host: "[::ffff:100.127.255.254]"},
		{name: "mixed answers", host: "example.test", resolved: []net.IPAddr{
			{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("100.65.0.1")},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dialer := &captureDialer{}
			client := NewHTTPClient(t.Context(), Options{Resolver: staticResolver{addrs: test.resolved}, Dialer: dialer})
			response, err := client.Get("http://" + test.host + "/manual.pdf")
			if response != nil {
				_ = response.Body.Close()
			}
			if !errors.Is(err, ErrPrivateAddress) || dialer.address != "" {
				t.Fatalf("shared address was not rejected before dial: address=%q err=%v", dialer.address, err)
			}
		})
	}
}
