package digitaltarget

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
)

var ErrUnsafeTarget = errors.New("das Ziel muss ausschließlich private IP-Adressen im lokalen Netzwerk verwenden")

type Resolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

// ResolvePrivateIP validates every answer and returns a numeric address for the transport.
func ResolvePrivateIP(ctx context.Context, host string, resolver Resolver) (netip.Addr, error) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return netip.Addr{}, ErrUnsafeTarget
	}
	if address, err := netip.ParseAddr(host); err == nil {
		address = address.Unmap()
		if !address.IsPrivate() || address.Zone() != "" {
			return netip.Addr{}, ErrUnsafeTarget
		}
		return address, nil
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
		ip = ip.Unmap()
		if !ok || !ip.IsPrivate() || address.Zone != "" {
			return netip.Addr{}, ErrUnsafeTarget
		}
		if !selected.IsValid() {
			selected = ip
		}
	}
	return selected, nil
}
