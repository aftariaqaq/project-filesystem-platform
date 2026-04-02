package collection

import (
	"encoding/json"
	"net/http"
	"strings"

	collectionskills "github.com/minghao/project-filesystem-platform/internal/collection/skills"
)

type SkillsHandler struct {
	skills collectionskills.Service
}

func NewSkillsHandler(skills collectionskills.Service) SkillsHandler {
	return SkillsHandler{skills: skills}
}

func (h SkillsHandler) HandleSkills(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 || parts[0] != "projects" || parts[2] != "skills" {
		http.NotFound(w, r)
		return
	}

	switch {
	case r.Method == http.MethodPost && len(parts) == 4 && parts[3] == "submissions":
		var manifest collectionskills.SubmissionManifest
		if err := json.NewDecoder(r.Body).Decode(&manifest); err != nil {
			writeCollectionError(w, http.StatusBadRequest, "invalid_request", "invalid submission payload")
			return
		}

		result, err := h.skills.Submit(r.Context(), parts[1], manifest)
		if err != nil {
			status := http.StatusInternalServerError
			code := "internal_error"
			if strings.Contains(err.Error(), "required") {
				status = http.StatusBadRequest
				code = "invalid_request"
			}
			writeCollectionError(w, status, code, err.Error())
			return
		}

		writeCollectionJSON(w, http.StatusCreated, result)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func writeCollectionJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeCollectionError(w http.ResponseWriter, status int, code, message string) {
	writeCollectionJSON(w, status, map[string]any{
		"status": "error",
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}
