package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSkillSubmissionIsDeduplicatedByLocalSkillIDAndRevision(t *testing.T) {
	ctx := newCollectionContext(t)

	first := submitSkill(t, ctx.Handler, ctx.ProjectID, sampleSkillManifest("ls-1", "tree-sha256:a"))
	second := submitSkill(t, ctx.Handler, ctx.ProjectID, sampleSkillManifest("ls-1", "tree-sha256:a"))
	if second.Accepted {
		t.Fatal("expected duplicate submission to be skipped")
	}
	if first.SubmissionID == "" {
		t.Fatal("expected accepted submission id")
	}
}

func TestNewLocalSkillIsAccepted(t *testing.T) {
	ctx := newCollectionContext(t)

	result := submitSkill(t, ctx.Handler, ctx.ProjectID, sampleSkillManifest("ls-2", "tree-sha256:b"))
	if !result.Accepted {
		t.Fatal("expected submission to be accepted")
	}
	if result.SubmissionID == "" {
		t.Fatal("expected submission id")
	}

	eventType := latestOutboxEventType(t, ctx.DB, ctx.ProjectID)
	if eventType == "" {
		t.Fatal("expected outbox event for accepted skill")
	}
}

type collectionContext struct {
	DB        *pgxpool.Pool
	Handler   http.Handler
	ProjectID string
}

type skillSubmissionResponse struct {
	SubmissionID string `json:"submission_id"`
	Accepted     bool   `json:"accepted"`
}

func newCollectionContext(t *testing.T) collectionContext {
	t.Helper()

	db := newTestDB(t)
	applyMigrations(t, db)
	handler := newControlPlaneServerWithDB(t, db)
	projectID := createProject(t, handler, "collection-project")

	return collectionContext{
		DB:        db,
		Handler:   handler,
		ProjectID: projectID,
	}
}

func submitSkill(t *testing.T, handler http.Handler, projectID string, payload map[string]any) skillSubmissionResponse {
	t.Helper()

	resp := collectionPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/skills/submissions", payload)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body skillSubmissionResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode submission response: %v", err)
	}
	return body
}

func collectionPlaneRequest(t *testing.T, handler http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal collection payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Authorization", "Bearer collection-token")
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func latestOutboxEventType(t *testing.T, db *pgxpool.Pool, projectID string) string {
	t.Helper()

	var eventType string
	if err := db.QueryRow(context.Background(), `
		select event_type
		from outbox_events
		where project_id = $1
		order by created_at desc
		limit 1
	`, projectID).Scan(&eventType); err != nil {
		t.Fatalf("query outbox event: %v", err)
	}
	return eventType
}

func sampleSkillManifest(localSkillID, revision string) map[string]any {
	return map[string]any{
		"local_skill_id":      localSkillID,
		"skill_name":          "rack-layout-helper",
		"origin_type":         "local_new",
		"local_revision_hint": revision,
		"package_name":        localSkillID + ".zip",
		"package_checksum":    "sha256:abcd",
		"package_size":        1024,
		"source_user":         "zhangsan",
		"source_agent":        "designer.zhang.agent",
		"source_host":         "host-01",
		"source_local_path":   "C:/Users/zhangsan/.codex/skills/rack-layout-helper",
		"classification":      "new_skill_candidate",
		"manifest_version":    1,
	}
}