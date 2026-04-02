package http

import (
	stdhttp "net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	controlhandlers "github.com/minghao/project-filesystem-platform/internal/api/http/control"
	controlpolicies "github.com/minghao/project-filesystem-platform/internal/control/policies"
	controlprojects "github.com/minghao/project-filesystem-platform/internal/control/projects"
	controltemplates "github.com/minghao/project-filesystem-platform/internal/control/templates"
	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformmiddleware "github.com/minghao/project-filesystem-platform/internal/platform/http/middleware"
)

type Dependencies struct {
	DB *pgxpool.Pool
}

func NewRouter(cfg platformconfig.Config, deps ...Dependencies) stdhttp.Handler {
	mux := stdhttp.NewServeMux()
	auth := platformmiddleware.NewAuthenticator(cfg)

	mux.Handle("/healthz", auth.AllowAnonymous(stdhttp.HandlerFunc(Healthz)))

	var resolved Dependencies
	if len(deps) > 0 {
		resolved = deps[0]
	}

	if resolved.DB != nil {
		projectsService := controlprojects.NewService(resolved.DB)
		templatesService := controltemplates.NewService(resolved.DB)
		policiesService := controlpolicies.NewService(resolved.DB)
		projectsHandler := controlhandlers.NewProjectsHandler(projectsService, templatesService)
		policiesHandler := controlhandlers.NewPoliciesHandler(policiesService)

		mux.Handle("/projects", auth.Require(platformmiddleware.SurfaceControl, stdhttp.HandlerFunc(projectsHandler.HandleProjects)))
		mux.Handle("/projects/", auth.Require(platformmiddleware.SurfaceControl, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if strings.HasSuffix(r.URL.Path, "/policy-version/current") {
				policiesHandler.HandleCurrentPolicyVersion(w, r)
				return
			}
			projectsHandler.HandleProjectSubroutes(w, r)
		})))
	}

	return mux
}
