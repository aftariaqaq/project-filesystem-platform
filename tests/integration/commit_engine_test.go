package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestExplicitCommitCreatesFileVersionAndSnapshot(t *testing.T) {
	ctx := newProjectContext(t)

	contentRef := uploadObject(t, ctx.Handler, ctx.ProjectID, []byte(`{"name":"site-a"}`))
	resp := commitUpdate(t, ctx, contentRef, ctx.BaseSnapshotID)
	if resp.ResultSnapshotID == "" || resp.ChangeSetID == "" {
		t.Fatal("expected snapshot and change_set ids")
	}
	if resp.ResultSnapshotID == ctx.BaseSnapshotID {
		t.Fatal("expected a new snapshot id")
	}
}

func TestCommitRejectsConflictWhenBaseSnapshotIsStale(t *testing.T) {
	ctx := newProjectContext(t)
	staleBase := ctx.BaseSnapshotID

	firstRef := uploadObject(t, ctx.Handler, ctx.ProjectID, []byte(`{"name":"site-a"}`))
	_ = commitUpdate(t, ctx, firstRef, staleBase)

	secondRef := uploadObject(t, ctx.Handler, ctx.ProjectID, []byte(`{"name":"site-b"}`))
	resp := commitUpdateRequest(t, ctx.Handler, ctx.ProjectID, staleBase, secondRef)
	if resp.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body struct {
		Status            string `json:"status"`
		CurrentSnapshotID string `json:"current_snapshot_id"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode conflict response: %v", err)
	}
	if body.Status != "conflict" {
		t.Fatalf("expected conflict status, got %s", body.Status)
	}
	if body.CurrentSnapshotID == "" {
		t.Fatal("expected current snapshot id in conflict response")
	}
}

type projectContext struct {
	DB             *pgxpool.Pool
	Handler        http.Handler
	ProjectID      string
	BaseSnapshotID string
}

type commitResponse struct {
	ResultSnapshotID string `json:"result_snapshot_id"`
	ChangeSetID      string `json:"change_set_id"`
}

func newProjectContext(t *testing.T) projectContext {
	t.Helper()

	db := newTestDB(t)
	applyMigrations(t, db)
	handler := newControlPlaneServerWithDB(t, db)
	projectID := createProject(t, handler, "commit-project")
	initWorkspaceTemplate(t, handler, projectID, sampleTemplate())
	base := fetchLatestSnapshot(t, db, projectID)

	return projectContext{
		DB:             db,
		Handler:        handler,
		ProjectID:      projectID,
		BaseSnapshotID: base.SnapshotID,
	}
}

func uploadObject(t *testing.T, handler http.Handler, projectID string, content []byte) string {
	t.Helper()

	resp := dataPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/content-objects", map[string]any{
		"content":      string(content),
		"content_type": "application/json",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body struct {
		ContentRef string `json:"content_ref"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}

	return body.ContentRef
}

func commitUpdate(t *testing.T, ctx projectContext, contentRef, baseSnapshotID string) commitResponse {
	t.Helper()

	resp := commitUpdateRequest(t, ctx.Handler, ctx.ProjectID, baseSnapshotID, contentRef)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body commitResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode commit response: %v", err)
	}
	return body
}

func commitUpdateRequest(t *testing.T, handler http.Handler, projectID, baseSnapshotID, contentRef string) *httptest.ResponseRecorder {
	t.Helper()

	return dataPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/commits", map[string]any{
		"base_snapshot_id": baseSnapshotID,
		"message":          "update site json",
		"author_user":      "surveyor.zhang",
		"author_agent":     "surveyor.zhang.agent",
		"operations": []map[string]any{
			{
				"op":          "update_file",
				"path":        "/workspace/工勘/结构化数据/site-A.json",
				"content_ref": contentRef,
			},
		},
	})
}

func dataPlaneRequest(t *testing.T, handler http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	var reader *bytes.Reader
	if payload == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal data plane payload: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer data-token")
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}