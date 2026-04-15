package data

import (
	"encoding/json"
	"net/http"
	"strings"

	versioning "github.com/minghao/project-filesystem-platform/internal/versioning"
)

type FilesHandler struct {
	reads versioning.ReadService
}

func NewFilesHandler(reads versioning.ReadService) FilesHandler {
	return FilesHandler{reads: reads}
}

func (h FilesHandler) HandleFiles(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 || parts[0] != "projects" || parts[2] != "files" {
		http.NotFound(w, r)
		return
	}

	switch {
	case r.Method == http.MethodGet && parts[3] == "by-path":
		path := r.URL.Query().Get("path")
		record, err := h.reads.GetByPath(r.Context(), parts[1], path, r.URL.Query().Get("snapshot_id"))
		if err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, record)
	case r.Method == http.MethodGet && parts[3] == "history":
		path := r.URL.Query().Get("path")
		history, err := h.reads.History(r.Context(), parts[1], path)
		if err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, history)
	case r.Method == http.MethodGet && parts[3] == "children":
		path := r.URL.Query().Get("path")
		children, err := h.reads.ListChildren(r.Context(), parts[1], path, r.URL.Query().Get("snapshot_id"))
		if err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, children)
	case r.Method == http.MethodGet && parts[3] == "tree":
		path := r.URL.Query().Get("path")
		tree, err := h.reads.Tree(r.Context(), parts[1], path, r.URL.Query().Get("snapshot_id"))
		if err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, tree)
	case r.Method == http.MethodPost && parts[3] == "batch-get-latest":
		var req versioning.BatchLatestRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeDataError(w, http.StatusBadRequest, "invalid_request", "invalid batch request")
			return
		}
		records, err := h.reads.BatchLatest(r.Context(), parts[1], req.Paths)
		if err != nil {
			writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
			return
		}
		writeDataJSON(w, http.StatusOK, records)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}