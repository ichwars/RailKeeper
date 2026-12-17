package application

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"railkeeper/backend/internal/digitaltarget"
)

func TestZ21TransportRejectsUnapprovedDestinationsBeforeDial(t *testing.T) {
	for _, test := range []struct {
		name, host string
		port       int
		answers    []net.IPAddr
	}{
		{name: "loopback", host: "127.0.0.1", port: 21105},
		{name: "link local", host: "fe80::1", port: 21105},
		{name: "public", host: "203.0.113.12", port: 21105},
		{name: "shared address", host: "100.64.0.12", port: 21105},
		{name: "mixed answers", host: "station.example.test", port: 21105, answers: []net.IPAddr{
			{IP: net.ParseIP("192.168.20.21")}, {IP: net.ParseIP("127.0.0.1")},
		}},
		{name: "unlisted private IP", host: "192.168.20.22", port: 21105},
		{name: "unlisted valid port", host: "192.168.20.21", port: 21106},
		{name: "unapproved port", host: "192.168.20.21", port: 12345},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := NewDigitalCenterService(WithDigitalCenterTargets(testDigitalTargets(t, "z21=192.168.20.21:21105")))
			service.z21Resolver = &cs3ResolverStub{addresses: test.answers}
			service.z21DialContext = func(context.Context, string, string) (net.Conn, error) {
				t.Fatal("rejected destination reached the dialer")
				return nil, nil
			}
			input := DigitalCenterConnectionInput{Host: test.host, Port: test.port}
			result, err := service.TestZ21Connection(t.Context(), input)
			if err != nil || result == nil || result.Connected ||
				(!strings.Contains(result.Message, "private IP-Adressen") && !strings.Contains(result.Message, "UDP-Port") && !strings.Contains(result.Message, "Serverkonfiguration")) {
				t.Fatalf("unsafe destination result=%#v err=%v", result, err)
			}
		})
	}
}

func TestZ21TransportPinsResolvedPrivateAddressAndAllowsAlternatePort(t *testing.T) {
	service := NewDigitalCenterService(WithDigitalCenterTargets(testDigitalTargets(t, "z21=[fd00::21]:21106,z21=192.168.20.21:21106")))
	resolver := &cs3ResolverStub{addresses: []net.IPAddr{
		{IP: net.ParseIP("fd00::21")}, {IP: net.ParseIP("192.168.20.21")},
	}}
	service.z21Resolver = resolver
	stopped := errors.New("synthetic dial stopped")
	service.z21DialContext = func(_ context.Context, network, destination string) (net.Conn, error) {
		if network != "udp" || destination != "[fd00::21]:21106" {
			t.Fatalf("dialed %s %s, want pinned private UDP address", network, destination)
		}
		return nil, stopped
	}
	input := DigitalCenterConnectionInput{Host: "station.example.test.", Port: 21106}
	_, err := service.exchangeZ21UDP(t.Context(), input, z21SerialNumberCommand())
	if !errors.Is(err, stopped) || resolver.calls != 1 {
		t.Fatalf("validated dial err=%v, resolver calls=%d", err, resolver.calls)
	}
}

func testDigitalTargets(t *testing.T, entries string) digitaltarget.Allowlist {
	t.Helper()
	targets, err := digitaltarget.ParseAllowlist(entries)
	if err != nil {
		t.Fatal(err)
	}
	return targets
}
