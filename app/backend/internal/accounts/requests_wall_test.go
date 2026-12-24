package accounts

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestsWallAllowAndDeny(t *testing.T) {
	t.Parallel()
	okHandler := RequestsWall(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	allow := []struct{ method, path string }{
		{http.MethodGet, "/"},
		{http.MethodGet, "/login"},
		{http.MethodGet, "/requests"},
		{http.MethodGet, "/explore"},
		{http.MethodGet, "/invite/abc123"},
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodPost, "/api/v1/auth/login"},
		{http.MethodPost, "/api/v1/auth/invites/abc123"},
		{http.MethodGet, "/api/v1/public/languages"},
		{http.MethodGet, "/api/v1/languages/de/pack"},
		{http.MethodGet, "/api/v1/asks"},
		{http.MethodPost, "/api/v1/asks"},
		{http.MethodGet, "/api/v1/asks/limit"},
		{http.MethodDelete, "/api/v1/asks/42"},
		{http.MethodGet, "/api/v1/discover"},
		{http.MethodGet, "/api/v1/metadata/search?q=dune"},
		{http.MethodPut, "/api/v1/metadata/movie/123/follow"},
		{http.MethodGet, "/api/v1/titles/10/follow"},
		{http.MethodGet, "/api/v1/titles/10/artwork"},
		{http.MethodGet, "/api/v1/my/profile"},
		{http.MethodPut, "/api/v1/my/alerts"},
		{http.MethodGet, "/api/v1/messages"},
		{http.MethodPost, "/api/v1/messages/read"},
	}
	for _, c := range allow {
		rec := httptest.NewRecorder()
		okHandler.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s %s = %d, want 200", c.method, c.path, rec.Code)
		}
	}

	deny := []struct{ method, path string }{
		{http.MethodGet, "/settings"},
		{http.MethodGet, "/system"},
		{http.MethodGet, "/ai"},
		{http.MethodGet, "/healthz"},
		{http.MethodGet, "/ping"},
		{http.MethodGet, "/api/v1/settings/asks"},
		{http.MethodPut, "/api/v1/settings/ai"},
		{http.MethodGet, "/api/v1/sources"},
		{http.MethodPost, "/api/v1/sources/handoff"},
		{http.MethodGet, "/api/v1/downloaders"},
		{http.MethodGet, "/api/v1/backups"},
		{http.MethodPost, "/api/v1/auth/owner-reset/code"},
		{http.MethodPost, "/api/v1/auth/setup"},
		{http.MethodGet, "/api/v1/auth/invites"},
		{http.MethodPost, "/api/v1/auth/invites"},
		{http.MethodPost, "/api/v1/auth/ai-connect"},
		{http.MethodPost, "/api/v1/languages/de"},
		{http.MethodDelete, "/api/v1/languages/de"},
		{http.MethodPost, "/api/v1/asks/42/approve"},
		{http.MethodPost, "/api/v1/asks/remove"},
		{http.MethodGet, "/sonarr/api/v3/series"},
		{http.MethodGet, "/radarr/api/v3/movie"},
		{http.MethodGet, "/lidarr/api/v1/artist"},
		{http.MethodPost, "/mcp"},
		{http.MethodPost, "/api/v1/mcp"},
		{http.MethodGet, "/oauth/authorize"},
		{http.MethodPost, "/oauth/token"},
		{http.MethodGet, "/api/v1/openapi.json"},
		{http.MethodGet, "/api/v1/users"},
	}
	for _, c := range deny {
		rec := httptest.NewRecorder()
		okHandler.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s = %d Cache-Control=%q, want 404 and no-store", c.method, c.path, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}

	// Encoded RawPath and Upgrade requests are always refused.
	raw := httptest.NewRequest(http.MethodGet, "/api/v1/asks", nil)
	raw.URL.RawPath = "/api/v1/%61sks"
	recRaw := httptest.NewRecorder()
	okHandler.ServeHTTP(recRaw, raw)
	if recRaw.Code != http.StatusNotFound {
		t.Errorf("RawPath request = %d, want 404", recRaw.Code)
	}

	upg := httptest.NewRequest(http.MethodGet, "/api/v1/asks", nil)
	upg.Header.Set("Upgrade", "websocket")
	recUpg := httptest.NewRecorder()
	okHandler.ServeHTTP(recUpg, upg)
	if recUpg.Code != http.StatusNotFound {
		t.Errorf("Upgrade request = %d, want 404", recUpg.Code)
	}
}
