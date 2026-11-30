package api

import (
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Local setup is reachable before authentication, so check the actual TCP peer,
// the requested authority and the browser origin independently of proxy settings.
func permitsLocalSetup(r *http.Request, bound string) bool {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || !peer.Addr().Unmap().IsLoopback() {
		return false
	}
	_, port, err := net.SplitHostPort(bound)
	if err != nil {
		return false
	}
	host, localhost := r.Host, net.JoinHostPort("localhost", port)
	// Browsers omit the default HTTP port from the authority and origin.
	if port == "80" {
		host = strings.TrimSuffix(host, ":80")
		bound = strings.TrimSuffix(bound, ":80")
		localhost = "localhost"
	}
	if host != bound && host != localhost {
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) != 1 || origins[0] != "http://"+host {
		return false
	}
	for header := range r.Header {
		header = strings.ToLower(header)
		if header == "forwarded" || strings.HasPrefix(header, "x-forwarded-") || header == "x-real-ip" || header == "via" {
			return false
		}
	}
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && contentType == "application/json"
}
