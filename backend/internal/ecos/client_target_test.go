package ecos

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

type testResolver func(context.Context, string) ([]net.IPAddr, error)

func (lookup testResolver) LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	return lookup(ctx, host)
}

func TestClientDialsOnlyValidatedPrivateTarget(t *testing.T) {
	stopped := errors.New("stop at socket")
	for _, tc := range []struct {
		name, host string
		port       int
		answers    []string
		wantDial   string
	}{
		{name: "private DNS", host: "station.example.test", answers: []string{"::ffff:192.168.20.21", "fd00::42"}, wantDial: "192.168.20.21:15471"},
		{name: "private IPv6", host: "fd00::42", port: DefaultPort, wantDial: "[fd00::42]:15471"},
		{name: "mixed DNS", host: "station.example.test", answers: []string{"192.168.20.21", "127.0.0.1"}},
		{name: "public DNS", host: "station.example.test", answers: []string{"192.0.2.1"}},
		{name: "no DNS result", host: "station.example.test"},
		{name: "loopback", host: "127.0.0.1", port: DefaultPort},
		{name: "unspecified", host: "::", port: DefaultPort},
		{name: "link local", host: "169.254.1.1", port: DefaultPort},
		{name: "shared address", host: "100.64.0.1", port: DefaultPort},
		{name: "multicast", host: "224.0.0.1", port: DefaultPort},
		{name: "unrelated port", host: "192.168.20.21", port: 80},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient(time.Second)
			lookups := 0
			client.resolver = testResolver(func(_ context.Context, host string) ([]net.IPAddr, error) {
				if host != "station.example.test" {
					t.Fatalf("unexpected resolution of %q", host)
				}
				lookups++
				var addresses []net.IPAddr
				for _, answer := range tc.answers {
					addresses = append(addresses, net.IPAddr{IP: net.ParseIP(answer)})
				}
				return addresses, nil
			})
			client.DialContext = func(_ context.Context, network, address string) (net.Conn, error) {
				if network != "tcp" || address != tc.wantDial {
					t.Fatalf("unexpected dial: %s %s", network, address)
				}
				return nil, stopped
			}
			_, _, err := client.Dial(t.Context(), Target{Host: tc.host, Port: tc.port})
			if err == nil || errors.Is(err, stopped) != (tc.wantDial != "") {
				t.Fatalf("unexpected dial result: %v", err)
			}
			if tc.host == "station.example.test" && lookups != 1 {
				t.Fatalf("DNS lookups = %d, want one", lookups)
			}
		})
	}
}
