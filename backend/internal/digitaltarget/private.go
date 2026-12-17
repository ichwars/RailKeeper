package digitaltarget

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
)

const (
	AllowlistEnv     = "RAILKEEPER_DIGITAL_CENTER_TARGETS"
	ECoS             = "ecos"
	Z21              = "z21"
	CS3              = "cs3"
	ECoSTCPPort      = 15471
	ECoSWebPort      = 80
	Z21Port          = 21105
	Z21AlternatePort = 21106
)

var (
	ErrUnsafeTarget     = errors.New("das Ziel muss ausschließlich private IP-Adressen im lokalen Netzwerk verwenden")
	ErrTargetNotAllowed = errors.New("das Ziel ist in der Serverkonfiguration nicht freigegeben")
)

type Resolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

// Allowlist optionally restricts the private endpoints allowed for each protocol.
type Allowlist struct {
	entries map[endpointType]map[netip.Addr]struct{}
}

type endpointType struct {
	protocol string
	port     uint16
}

func validPort(protocol string, port int) bool {
	switch protocol {
	case ECoS:
		return port == ECoSTCPPort || port == ECoSWebPort
	case Z21:
		return port == Z21Port || port == Z21AlternatePort
	case CS3:
		return port > 0 && port <= 65535
	default:
		return false
	}
}

func ParseAllowlist(value string) (Allowlist, error) {
	if strings.TrimSpace(value) == "" {
		return Allowlist{}, nil
	}
	entries := make(map[endpointType]map[netip.Addr]struct{})
	for i, entry := range strings.Split(value, ",") {
		protocol, target, found := strings.Cut(strings.TrimSpace(entry), "=")
		address, err := netip.ParseAddrPort(strings.TrimSpace(target))
		if !found || err != nil || !validPort(protocol, int(address.Port())) || !privateIP(address.Addr()) {
			return Allowlist{}, fmt.Errorf("%s: Eintrag %d benötigt ein gültiges Geräteprotokoll und eine private IP mit zulässigem Port", AllowlistEnv, i+1)
		}
		key := endpointType{protocol: protocol, port: address.Port()}
		if entries[key] == nil {
			entries[key] = make(map[netip.Addr]struct{})
		}
		entries[key][address.Addr().Unmap()] = struct{}{}
	}
	return Allowlist{entries: entries}, nil
}

// Configured reports whether the server provided an explicit allowlist.
func (a Allowlist) Configured() bool {
	return len(a.entries) != 0
}

// Resolve validates every answer and returns a numeric address for the transport.
func (a Allowlist) Resolve(ctx context.Context, protocol, host string, port int, resolver Resolver) (netip.Addr, error) {
	if !validPort(protocol, port) {
		return netip.Addr{}, ErrTargetNotAllowed
	}
	approved := a.entries[endpointType{protocol: protocol, port: uint16(port)}]
	if a.Configured() && len(approved) == 0 {
		return netip.Addr{}, ErrTargetNotAllowed
	}
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return netip.Addr{}, ErrUnsafeTarget
	}
	if address, err := netip.ParseAddr(host); err == nil {
		if err := checkAddress(approved, address); err != nil {
			return netip.Addr{}, err
		}
		return address.Unmap(), nil
	}
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	addresses, err := resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return netip.Addr{}, err
	}
	if len(addresses) == 0 {
		return netip.Addr{}, errors.New("hostname lieferte keine IP-Adresse")
	}
	var selected netip.Addr
	for _, address := range addresses {
		ip, ok := netip.AddrFromSlice(address.IP)
		if !ok || address.Zone != "" {
			return netip.Addr{}, ErrUnsafeTarget
		}
		if err := checkAddress(approved, ip); err != nil {
			return netip.Addr{}, err
		}
		if !selected.IsValid() {
			selected = ip.Unmap()
		}
	}
	return selected, nil
}

func privateIP(address netip.Addr) bool {
	return address.Zone() == "" && address.Unmap().IsPrivate()
}

func checkAddress(approved map[netip.Addr]struct{}, address netip.Addr) error {
	if !privateIP(address) {
		return ErrUnsafeTarget
	}
	if _, ok := approved[address.Unmap()]; approved != nil && !ok {
		return ErrTargetNotAllowed
	}
	return nil
}
