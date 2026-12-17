package application

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
)

var errUnsafeDigitalCenterTarget = errors.New("das Ziel muss ausschließlich private IP-Adressen im lokalen Netzwerk verwenden")

type digitalCenterIPResolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

// Resolve once, validate every answer, and hand the selected numeric address to the transport.
func resolvePrivateDigitalCenterIP(ctx context.Context, host string, resolver digitalCenterIPResolver) (netip.Addr, error) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return netip.Addr{}, errUnsafeDigitalCenterTarget
	}
	if address, err := netip.ParseAddr(host); err == nil {
		address = address.Unmap()
		if !address.IsPrivate() || address.Zone() != "" {
			return netip.Addr{}, errUnsafeDigitalCenterTarget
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
			return netip.Addr{}, errUnsafeDigitalCenterTarget
		}
		if !selected.IsValid() {
			selected = ip
		}
	}
	return selected, nil
}
