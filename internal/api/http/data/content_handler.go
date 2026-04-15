package data

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	blobstore "github.com/minghao/project-filesystem-platform/internal/storage/blob"
)

type ContentHandler struct {
	db    *pgxpool.Pool
	store blobstore.Store
}

type uploadContentRequest struct {
	Content     string `json:"content"`
	ContentType string `json:"content_type"`
}

func NewContentHandler(db *pgxpool.Pool, store blobstore.Store) ContentHandler {
	return ContentHandler{db: db, store: store}
}

func (h ContentHandler) HandleContentObjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "projects" || parts[2] != "content-objects" {
		http.NotFound(w, r)
		return
	}

	var req uploadContentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDataError(w, http.StatusBadRequest, "invalid_request", "invalid content payload")
		return
	}

	object, err := h.store.Put(r.Context(), blobstore.PutRequest{
		Content:     []byte(req.Content),
		ContentType: req.ContentType,
	})
	if err != nil {
		writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if _, err := h.db.Exec(r.Context(), `
		insert into content_objects (content_ref, checksum, content_type, size_bytes, blob_path)
		values ($1, $2, $3, $4, $5)
		on conflict (content_ref) do nothing
	`, object.ContentRef, object.Checksum, object.ContentType, object.Size, object.BlobPath); err != nil {
		writeDataError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeDataJSON(w, http.StatusCreated, object)
}