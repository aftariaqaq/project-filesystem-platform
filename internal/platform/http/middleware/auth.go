package middleware

import (
	"net/http"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
)

type Surface string

const (
	SurfaceControl    Surface = "control"
	SurfaceData       Surface = "data"
	SurfaceCollection Surface = "collection"
	SurfaceAdmin      Surface = "admin"
)

type Authenticator struct {
	tokens map[Surface]string
}

func NewAuthenticator(cfg platformconfig.Config) Authenticator {
	return Authenticator{
		tokens: map[Surface]string{
			SurfaceControl:    cfg.ControlPlaneKey,
			SurfaceData:       cfg.DataPlaneKey,
			SurfaceCollection: cfg.CollectionKey,
			SurfaceAdmin:      cfg.AdminKey,
		},
	}
}

func (a Authenticator) AllowAnonymous(next http.Handler) http.Handler {
	return next
}

func (a Authenticator) Require(scope Surface, next http.Handler) http.Handler {
	expected := a.tokens[scope]
	if expected == "" {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+expected {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":"error","error":{"code":"unauthorized","message":"missing or invalid token"}}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}