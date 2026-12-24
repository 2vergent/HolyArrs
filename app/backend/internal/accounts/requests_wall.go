package accounts

import (
	"net/http"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// RequestsWall restricts an internet-facing listener to Requests, Explore,
// user sign-in, and static assets, returning 404 for admin, settings,
// owner-reset, setup, source hand-off, *arr compat, and AI/MCP endpoints.
func RequestsWall(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsRequestsRoute(r) {
			w.Header().Set("Cache-Control", "no-store")
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// IsRequestsRoute reports whether r is allowed on the Requests-only public listener.
func IsRequestsRoute(r *http.Request) bool {
	if r.URL.RawPath != "" || r.Header.Get("Upgrade") != "" {
		return false
	}
	p := r.URL.Path
	m := r.Method
	read := m == http.MethodGet || m == http.MethodHead

	// Static frontend assets and public SPA entry pages (never admin routes).
	if read && webserver.IsAsset(p) {
		return true
	}
	if read && !strings.HasPrefix(p, "/api/") && requestsPage(p) {
		return true
	}

	// Never expose *arr compat, MCP, OAuth, health probes, or source hand-off.
	if ArrSide(p) != "" || mcpPath(p) || strings.HasPrefix(p, "/oauth/") || strings.HasPrefix(p, "/.well-known/oauth-") {
		return false
	}
	if p == "/healthz" || p == "/ping" || p == "/api/v1/sources/handoff" {
		return false
	}
	// Never expose owner reset, first-run setup, or AI connection approval.
	if strings.HasPrefix(p, "/api/v1/auth/owner-reset/") || strings.HasPrefix(p, "/api/v1/auth/setup") || strings.HasPrefix(p, "/api/v1/auth/ai-connect") {
		return false
	}

	// User sign-in, session, and self-service auth.
	switch p {
	case "/api/v1/auth/me", "/api/v1/auth/login", "/api/v1/auth/logout",
		"/api/v1/auth/login/2fa", "/api/v1/auth/plex/start", "/api/v1/auth/plex/finish",
		"/api/v1/auth/media-server/jellyfin", "/api/v1/auth/media-server/emby", "/api/v1/auth/media-server/silo":
		return true
	}
	// Public invite acceptance only (not invite listing/creation).
	if rest, ok := strings.CutPrefix(p, "/api/v1/auth/invites/"); ok && rest != "" && !strings.Contains(rest, "/") {
		return m == http.MethodGet || m == http.MethodPost
	}
	if m == http.MethodPost && inviteOutsidePath(p) {
		return true
	}

	// Public sign-in art, theme assets, language packs (read-only).
	if read && (strings.HasPrefix(p, "/api/v1/public/") ||
		(strings.HasPrefix(p, "/api/v1/languages/") && strings.HasSuffix(p, "/pack") && strings.Count(p, "/") == 5) ||
		p == "/api/v1/languages") {
		return true
	}

	// Requests (asks), Explore/Discover, Metadata, Collections, Search.
	if p == "/api/v1/asks" {
		return m == http.MethodGet || m == http.MethodPost
	}
	if p == "/api/v1/asks/limit" && read {
		return true
	}
	if rest, ok := strings.CutPrefix(p, "/api/v1/asks/"); ok && rest != "" && !strings.Contains(rest, "/") {
		return m == http.MethodGet || m == http.MethodDelete
	}
	if rest, ok := strings.CutPrefix(p, "/api/v1/asks/"); ok && strings.HasSuffix(rest, "/parts") && read {
		return true
	}
	if read && (p == "/api/v1/asked-by" ||
		strings.HasPrefix(p, "/api/v1/discover") ||
		strings.HasPrefix(p, "/api/v1/metadata/") ||
		strings.HasPrefix(p, "/api/v1/search") ||
		strings.HasPrefix(p, "/api/v1/collections")) {
		return true
	}
	// Follow/unfollow titles and metadata items.
	if strings.HasPrefix(p, "/api/v1/metadata/") && strings.HasSuffix(p, "/follow") {
		return m == http.MethodGet || m == http.MethodPut || m == http.MethodDelete
	}
	if rest, ok := strings.CutPrefix(p, "/api/v1/titles/"); ok {
		if strings.HasSuffix(rest, "/follow") {
			return m == http.MethodGet || m == http.MethodPut || m == http.MethodDelete
		}
		if read && strings.Contains(rest, "/artwork") {
			return true
		}
	}

	// Self-service profile, alerts, watchlist, messages, and live updates.
	if strings.HasPrefix(p, "/api/v1/my/") {
		return m == http.MethodGet || m == http.MethodPut || m == http.MethodPost
	}
	if (p == "/api/v1/messages" && read) || (p == "/api/v1/messages/read" && m == http.MethodPost) {
		return true
	}
	return false
}

func requestsPage(p string) bool {
	if p == "/" || p == "/login" || p == "/requests" || p == "/explore" || p == "/discover" || p == "/search" || p == "/profile" {
		return true
	}
	if rest, ok := strings.CutPrefix(p, "/invite/"); ok && rest != "" && !strings.Contains(rest, "/") {
		return true
	}
	return strings.HasPrefix(p, "/requests/") || strings.HasPrefix(p, "/explore/") || strings.HasPrefix(p, "/title/")
}
