package http

import (
	stdhttp "net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	adminservice "github.com/minghao/project-filesystem-platform/internal/admin"
	adminhandlers "github.com/minghao/project-filesystem-platform/internal/api/http/admin"
	collectionhandlers "github.com/minghao/project-filesystem-platform/internal/api/http/collection"
	controlhandlers "github.com/minghao/project-filesystem-platform/internal/api/http/control"
	datahandlers "github.com/minghao/project-filesystem-platform/internal/api/http/data"
	collectionskills "github.com/minghao/project-filesystem-platform/internal/collection/skills"
	controlpolicies "github.com/minghao/project-filesystem-platform/internal/control/policies"
	controlprojects "github.com/minghao/project-filesystem-platform/internal/control/projects"
	controltemplates "github.com/minghao/project-filesystem-platform/internal/control/templates"
	lockservice "github.com/minghao/project-filesystem-platform/internal/data/locks"
	jobservice "github.com/minghao/project-filesystem-platform/internal/jobs"
	outboxworker "github.com/minghao/project-filesystem-platform/internal/outbox"
	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformmiddleware "github.com/minghao/project-filesystem-platform/internal/platform/http/middleware"
	blobstore "github.com/minghao/project-filesystem-platform/internal/storage/blob"
	versioning "github.com/minghao/project-filesystem-platform/internal/versioning"
)

type Dependencies struct {
	DB        *pgxpool.Pool
	BlobStore blobstore.Store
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
		if resolved.BlobStore == nil {
			resolved.BlobStore = blobstore.NewMemoryStore()
		}

		worker := outboxworker.NewWorker(resolved.DB)
		projectsService := controlprojects.NewService(resolved.DB)
		templatesService := controltemplates.NewService(resolved.DB)
		policiesService := controlpolicies.NewService(resolved.DB)
		adminSvc := adminservice.NewService(resolved.DB)
		jobsSvc := jobservice.NewService(resolved.DB)
		projectsHandler := controlhandlers.NewProjectsHandler(projectsService, templatesService)
		policiesHandler := controlhandlers.NewPoliciesHandler(policiesService)
		contentHandler := datahandlers.NewContentHandler(resolved.DB, resolved.BlobStore)
		commitsHandler := datahandlers.NewCommitsHandler(versioning.NewCommitService(resolved.DB), worker)
		filesHandler := datahandlers.NewFilesHandler(versioning.NewReadService(resolved.DB))
		locksHandler := datahandlers.NewLocksHandler(lockservice.NewService(resolved.DB))
		skillsHandler := collectionhandlers.NewSkillsHandler(collectionskills.NewService(resolved.DB), worker)
		adminHandler := adminhandlers.NewHandler(adminSvc, jobsSvc)

		mux.Handle("/projects", auth.Require(platformmiddleware.SurfaceControl, stdhttp.HandlerFunc(projectsHandler.HandleProjects)))
		mux.Handle("/admin/", auth.Require(platformmiddleware.SurfaceAdmin, stdhttp.HandlerFunc(adminHandler.HandleAdmin)))
		mux.Handle("/jobs/", auth.Require(platformmiddleware.SurfaceAdmin, stdhttp.HandlerFunc(adminHandler.HandleJobs)))
		mux.Handle("/projects/", stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if strings.Contains(r.URL.Path, "/skills/submissions") {
				auth.Require(platformmiddleware.SurfaceCollection, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
					skillsHandler.HandleSkills(w, r)
				})).ServeHTTP(w, r)
				return
			}

			if strings.HasSuffix(r.URL.Path, "/content-objects") || strings.HasSuffix(r.URL.Path, "/commits") || strings.Contains(r.URL.Path, "/files/") || strings.Contains(r.URL.Path, "/locks") {
				auth.Require(platformmiddleware.SurfaceData, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
					if strings.HasSuffix(r.URL.Path, "/content-objects") {
						contentHandler.HandleContentObjects(w, r)
						return
					}
					if strings.HasSuffix(r.URL.Path, "/commits") {
						commitsHandler.HandleCommits(w, r)
						return
					}
					if strings.Contains(r.URL.Path, "/files/") {
						filesHandler.HandleFiles(w, r)
						return
					}
					locksHandler.HandleLocks(w, r)
				})).ServeHTTP(w, r)
				return
			}

			auth.Require(platformmiddleware.SurfaceControl, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
				if strings.HasSuffix(r.URL.Path, "/policy-version/current") {
					policiesHandler.HandleCurrentPolicyVersion(w, r)
					return
				}
				projectsHandler.HandleProjectSubroutes(w, r)
			})).ServeHTTP(w, r)
		}))
	}

	return mux
}