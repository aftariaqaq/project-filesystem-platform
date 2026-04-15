package admin

import (
	"encoding/json"
	"net/http"
	"strings"

	adminservice "github.com/minghao/project-filesystem-platform/internal/admin"
	jobservice "github.com/minghao/project-filesystem-platform/internal/jobs"
)

type Handler struct {
	admin adminservice.Service
	jobs  jobservice.Service
}

func NewHandler(admin adminservice.Service, jobs jobservice.Service) Handler {
	return Handler{admin: admin, jobs: jobs}
}

func (h Handler) HandleAdmin(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || parts[0] != "admin" || parts[1] != "projects" {
		http.NotFound(w, r)
		return
	}

	projectID := parts[2]
	switch {
	case r.Method == http.MethodPost && len(parts) == 6 && parts[3] == "locks" && parts[5] == "force-release":
		if err := h.admin.ForceReleaseLock(r.Context(), projectID, parts[4]); err != nil {
			writeAdminError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeAdminJSON(w, http.StatusOK, map[string]any{"released": true})
	case r.Method == http.MethodPost && len(parts) == 4 && parts[3] == "exception-acls":
		var req adminservice.ExceptionACLRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAdminError(w, http.StatusBadRequest, "invalid_request", "invalid exception acl payload")
			return
		}
		result, err := h.admin.CreateExceptionACL(r.Context(), projectID, req)
		if err != nil {
			status := http.StatusInternalServerError
			code := "internal_error"
			if strings.Contains(err.Error(), "required") {
				status = http.StatusBadRequest
				code = "invalid_request"
			}
			writeAdminError(w, status, code, err.Error())
			return
		}
		writeAdminJSON(w, http.StatusCreated, result)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h Handler) HandleJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 || parts[0] != "jobs" {
		http.NotFound(w, r)
		return
	}

	job, err := h.jobs.Get(r.Context(), parts[1])
	if err != nil {
		writeAdminError(w, http.StatusNotFound, "job_not_found", err.Error())
		return
	}
	writeAdminJSON(w, http.StatusOK, job)
}

func writeAdminJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeAdminError(w http.ResponseWriter, status int, code, message string) {
	writeAdminJSON(w, status, map[string]any{
		"status": "error",
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}