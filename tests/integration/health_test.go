package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformhttp "github.com/minghao/project-filesystem-platform/internal/platform/http"
)

func TestHealthz(t *testing.T) {
	srv := newTestServer(t)
	resp := performRequest(t, srv, http.MethodGet, "/healthz")
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if body := resp.Body.String(); body != "{\"status\":\"ok\"}" {
		t.Fatalf("expected body %q, got %q", "{\"status\":\"ok\"}", body)
	}
}

func newTestServer(t *testing.T) http.Handler {
	t.Helper()

	cfg := platformconfig.Config{
		APIAddr:         "127.0.0.1:0",
		ControlPlaneKey: "control-token",
		DataPlaneKey:    "data-token",
		CollectionKey:   "collection-token",
		AdminKey:        "admin-token",
	}

	return platformhttp.NewRouter(cfg)
}

func performRequest(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}