package data

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	versioning "github.com/minghao/project-filesystem-platform/internal/versioning"
)

type outboxRunner interface {
	RunPending(context.Context) error
}

type CommitsHandler struct {
	commits versioning.CommitService
	worker  outboxRunner
}

func NewCommitsHandler(commits versioning.CommitService, worker outboxRunner) CommitsHandler {
	return CommitsHandler{commits: commits, worker: worker}
}

func (h CommitsHandler) HandleCommits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "projects" || parts[2] != "commits" {
		http.NotFound(w, r)
		return
	}

	var req versioning.CommitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDataError(w, http.StatusBadRequest, "invalid_request", "invalid commit payload")
		return
	}

	result, err := h.commits.Commit(r.Context(), parts[1], req)
	if err != nil {
		var conflict versioning.ConflictError
		if errors.As(err, &conflict) {
			writeDataJSON(w, http.StatusConflict, map[string]any{
				"status":              "conflict",
				"project_id":          conflict.ProjectID,
				"base_snapshot_id":    conflict.BaseSnapshotID,
				"current_snapshot_id": conflict.CurrentSnapshotID,
				"message":             conflict.Error(),
			})
			return
		}

		var lockRequired versioning.LockRequiredError
		if errors.As(err, &lockRequired) {
			writeDataJSON(w, http.StatusConflict, map[string]any{
				"status": "error",
				"error": map[string]any{
					"code":    "lock_required",
					"message": lockRequired.Error(),
				},
			})
			return
		}

		status := http.StatusInternalServerError
		code := "internal_error"
		if strings.Contains(err.Error(), "required") {
			status = http.StatusBadRequest
			code = "invalid_request"
		}
		writeDataError(w, status, code, err.Error())
		return
	}

	writeDataJSON(w, http.StatusCreated, result)
	if h.worker != nil {
		go h.worker.RunPending(context.Background())
	}
}

func writeDataJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeDataError(w http.ResponseWriter, status int, code, message string) {
	writeDataJSON(w, status, map[string]any{
		"status": "error",
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}