package main

import (
	"errors"
	"net"
	"strings"
)

// localSetupAddress is empty when the first administrator must supply a code.
func localSetupAddress(windowsStandalone bool, bound net.Addr, publicURL string, proxies []string, requireCode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(requireCode)) {
	case "true":
		return "", nil
	case "", "false":
	default:
		return "", errors.New("RAILKEEPER_SETUP_REQUIRE_CODE must be true or false")
	}
	if !windowsStandalone || bound == nil || !addressIsLoopback(bound) || len(proxies) != 0 {
		return "", nil
	}
	if publicURL != "" && strings.TrimRight(publicURL, "/") != browserURL(bound.String()) {
		return "", nil
	}
	return bound.String(), nil
}
