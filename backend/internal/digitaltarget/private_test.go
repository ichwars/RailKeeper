package digitaltarget

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestParseAllowlistRejectsNonEndpoints(t *testing.T) {
	for _, input := range []string{
		"z21=192.168.1.2", "z21=192.168.1.2:80", "ecos=192.168.1.2:81",
		"z21=station.local:21105", "z21=127.0.0.1:21105", "cs3=[fd00::42%eth0]:80",
		"cs3=192.168.1.2:0", "z21=192.168.1.2:21105,,cs3=192.168.1.3:80",
	} {
		if _, err := ParseAllowlist(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

type answers []net.IPAddr

func (a answers) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) { return a, nil }

func TestAllowlistPinsOnlyApprovedEndpoint(t *testing.T) {
	list, err := ParseAllowlist("z21=192.168.1.2:21105,cs3=[fd00::42]:8080")
	if err != nil {
		t.Fatal(err)
	}
	validated, err := list.Resolve(t.Context(), Z21, "station.test", 21105, answers{{IP: net.ParseIP("::ffff:192.168.1.2")}})
	if err != nil || validated.String() != "192.168.1.2" {
		t.Fatalf("approved endpoint: %s (%v)", validated, err)
	}
	for _, test := range []struct {
		protocol, host string
		port           int
		answers        answers
	}{
		{Z21, "192.168.1.3", 21105, nil},
		{Z21, "192.168.1.2", 21106, nil},
		{CS3, "192.168.1.2", 21105, nil},
		{CS3, "fd00::42", 80, nil},
		{Z21, "station.test", 21105, answers{{IP: net.ParseIP("192.168.1.2")}, {IP: net.ParseIP("192.168.1.3")}}},
	} {
		_, err := list.Resolve(t.Context(), test.protocol, test.host, test.port, test.answers)
		if !errors.Is(err, ErrTargetNotAllowed) {
			t.Errorf("%+v: %v", test, err)
		}
	}
}

func TestAllowlistWithoutEntriesKeepsPrivateTargetValidation(t *testing.T) {
	targets, err := ParseAllowlist("  ")
	if err != nil || targets.Configured() {
		t.Fatalf("blank allowlist was treated as configured: %v", err)
	}
	address, err := targets.Resolve(t.Context(), Z21, "station.test", Z21AlternatePort,
		answers{{IP: net.ParseIP("::ffff:192.168.1.2")}, {IP: net.ParseIP("fd00::42")}})
	if err != nil || address.String() != "192.168.1.2" {
		t.Fatalf("private addresses were rejected or incorrectly pinned: %v (%v)", address, err)
	}
	for _, host := range []string{"127.0.0.1", "169.254.1.1", "192.0.2.1"} {
		if _, err := targets.Resolve(t.Context(), Z21, host, Z21Port, nil); !errors.Is(err, ErrUnsafeTarget) {
			t.Errorf("unsafe literal %s: %v", host, err)
		}
	}
	mixed := answers{{IP: net.ParseIP("192.168.1.2")}, {IP: net.ParseIP("127.0.0.1")}}
	if _, err := targets.Resolve(t.Context(), CS3, "station.test", 80, mixed); !errors.Is(err, ErrUnsafeTarget) {
		t.Errorf("mixed DNS result: %v", err)
	}
	if _, err := targets.Resolve(t.Context(), ECoS, "192.168.1.2", 81, nil); err == nil {
		t.Error("unsupported ECoS port was accepted")
	}
}
