package control

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	controlprojects "github.com/minghao/project-filesystem-platform/internal/control/projects"
	controltemplates "github.com/minghao/project-filesystem-platform/internal/control/templates"
)

type ProjectsHandler struct {
	projects  controlprojects.Service
	templates controltemplates.Service
}

func NewProjectsHandler(projects controlprojects.Service, templates controltemplates.Service) ProjectsHandler {
	return ProjectsHandler{
		projects:  projects,
		templates: templates,
	}
}

func (h ProjectsHandler) HandleProjects(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/projects" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req controlprojects.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid project payload")
		return
	}

	project, err := h.projects.CreateProject(r.Context(), req)
	if err != nil {
		writeProjectError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"project_id": project.ProjectID,
		"name":       project.Name,
	})
}

func (h ProjectsHandler) HandleProjectSubroutes(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 3 && parts[0] == "projects" && parts[2] == "workspace-template:init" {
		h.handleInitTemplate(w, r, parts[1])
		return
	}

	http.NotFound(w, r)
}

func (h ProjectsHandler) handleInitTemplate(w http.ResponseWriter, r *http.Request, projectID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req controltemplates.WorkspaceTemplateEnvelope
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid workspace template payload")
		return
	}

	result, err := h.templates.ApplyInitialTemplate(r.Context(), projectID, req)
	if err != nil {
		writeProjectError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func writeProjectError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	status := http.StatusInternalServerError
	code := "internal_error"
	if errors.Is(err, errors.New("project_id and name are required")) {
		status = http.StatusBadRequest
		code = "invalid_request"
	}

	if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "within /workspace") || strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "nested under") || strings.Contains(err.Error(), "unsupported") {
		status = http.StatusBadRequest
		code = "invalid_request"
	}

	writeError(w, status, code, err.Error())
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"status": "error",
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}