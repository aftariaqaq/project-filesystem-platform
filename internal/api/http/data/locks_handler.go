package data

import (
	"encoding/json"
	"net/http"
	"strings"

	lockservice "github.com/minghao/project-filesystem-platform/internal/data/locks"
)

type LocksHandler struct {
	locks lockservice.Service
}

func NewLocksHandler(locks lockservice.Service) LocksHandler {
	return LocksHandler{locks: locks}
}

func (h LocksHandler) HandleLocks(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || parts[0] != "projects" || parts[2] != "locks" {
		http.NotFound(w, r)
		return
	}

	switch {
	case r.Method == http.MethodPost && len(parts) == 3:
		var req lockservice.AcquireRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeDataError(w, http.StatusBadRequest, "invalid_request", "invalid lock request")
			return
		}
		lock, err := h.locks.Acquire(r.Context(), parts[1], req)
		if err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusCreated, lock)
	case r.Method == http.MethodPost && len(parts) == 5 && parts[4] == "renew":
		var req struct {
			Token string `json:"token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeDataError(w, http.StatusBadRequest, "invalid_request", "invalid renew request")
			return
		}
		if err := h.locks.Renew(r.Context(), parts[1], parts[3], req.Token); err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, map[string]any{"renewed": true})
	case r.Method == http.MethodPost && len(parts) == 5 && parts[4] == "release":
		var req struct {
			Token string `json:"token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeDataError(w, http.StatusBadRequest, "invalid_request", "invalid release request")
			return
		}
		if err := h.locks.Release(r.Context(), parts[1], parts[3], req.Token); err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, map[string]any{"released": true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}