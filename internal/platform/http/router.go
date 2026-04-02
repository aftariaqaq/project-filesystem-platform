package http

import (
	stdhttp "net/http"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformmiddleware "github.com/minghao/project-filesystem-platform/internal/platform/http/middleware"
)

func NewRouter(cfg platformconfig.Config) stdhttp.Handler {
	mux := stdhttp.NewServeMux()
	auth := platformmiddleware.NewAuthenticator(cfg)

	mux.Handle("/healthz", auth.AllowAnonymous(stdhttp.HandlerFunc(Healthz)))

	return mux
}
