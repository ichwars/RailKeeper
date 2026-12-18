package api

import (
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

func (a *App) checkLoginRequest(w http.ResponseWriter, r *http.Request) bool {
	contentTypes := r.Header.Values("Content-Type")
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if len(contentTypes) != 1 || err != nil || mediaType != "application/json" {
		respondProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Login requests require application/json.")
		return false
	}
	if !a.allowsLoginOrigin(r) {
		respondProblem(w, http.StatusForbidden, "invalid_origin", "Login requests must come from the RailKeeper origin.")
		return false
	}
	return true
}

func (a *App) allowsLoginOrigin(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "cross-site", "same-site":
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		// JSON API clients can omit browser headers. HTML forms cannot send application/json.
		return true
	}
	if len(origins) != 1 || strings.ContainsAny(origins[0], "?#") {
		return false
	}
	source := parseLoginHTTPURL(origins[0])
	return source != nil && source.Path == "" && sameLoginOrigin(source, a.loginTargetOrigin(r))
}

func (a *App) loginTargetOrigin(r *http.Request) *url.URL {
	public := parseLoginHTTPURL(a.publicURL)
	// With the public Host preserved, the configured public scheme also covers
	// TLS termination at proxies that are not configured for forwarded headers.
	if public != nil && sameLoginOrigin(public, &url.URL{Scheme: public.Scheme, Host: r.Host}) {
		return public
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	protos := r.Header.Values("X-Forwarded-Proto")
	if peer, err := netip.ParseAddrPort(r.RemoteAddr); err == nil && isTrustedProxy(peer.Addr().Unmap(), a.trustedProxyPrefixes) && len(protos) > 0 {
		if len(protos) != 1 || (protos[0] != "http" && protos[0] != "https") {
			return nil
		}
		if public != nil {
			// A trusted TLS-terminating proxy can rewrite Host to the upstream authority.
			return public
		}
		scheme = protos[0]
	}
	return &url.URL{Scheme: scheme, Host: r.Host}
}

func parseLoginHTTPURL(value string) *url.URL {
	parsed, err := url.Parse(value)
	if err != nil || parsed.User != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil
	}
	return parsed
}

func sameLoginOrigin(a, b *url.URL) bool {
	return a != nil && b != nil && a.Scheme == b.Scheme &&
		strings.EqualFold(a.Hostname(), b.Hostname()) && loginOriginPort(a) == loginOriginPort(b)
}

func loginOriginPort(origin *url.URL) string {
	if port := origin.Port(); port != "" {
		return port
	}
	if origin.Scheme == "https" {
		return "443"
	}
	return "80"
}
