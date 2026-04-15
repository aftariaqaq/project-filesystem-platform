package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformhttp "github.com/minghao/project-filesystem-platform/internal/platform/http"
)

func TestCreateProjectAndInitWorkspaceTemplate(t *testing.T) {
	srv := newControlPlaneServer(t)

	projectID := createProject(t, srv, "demo-project")
	initWorkspaceTemplate(t, srv, projectID, sampleTemplate())
	got := getCurrentPolicyVersion(t, srv, projectID)
	if got.Status != "effective" {
		t.Fatalf("expected effective policy version, got %s", got.Status)
	}
	if got.ProjectID != projectID {
		t.Fatalf("expected project_id %q, got %q", projectID, got.ProjectID)
	}
	if got.PolicyVersionID == "" {
		t.Fatal("expected policy version id")
	}
}

func TestRejectTemplateOutsideWorkspace(t *testing.T) {
	srv := newControlPlaneServer(t)
	projectID := createProject(t, srv, "invalid-template-project")

	template := sampleTemplate()
	template["workspace_template"].(map[string]any)["nodes"] = []map[string]any{
		{
			"id":   "bad-node",
			"name": "Bad Node",
			"path": "/logs/not-allowed",
			"type": "directory",
		},
	}

	resp := controlPlaneRequest(t, srv, http.MethodPost, "/projects/"+projectID+"/workspace-template:init", template)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.Code)
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error.Code != "invalid_request" {
		t.Fatalf("expected invalid_request, got %s", body.Error.Code)
	}
}

func newControlPlaneServer(t *testing.T) http.Handler {
	t.Helper()

	db := newTestDB(t)
	applyMigrations(t, db)

	return newControlPlaneServerWithDB(t, db)
}

func newControlPlaneServerWithDB(t *testing.T, db *pgxpool.Pool) http.Handler {
	t.Helper()

	cfg := platformconfig.Config{
		APIAddr:         "127.0.0.1:0",
		ControlPlaneKey: "control-token",
		DataPlaneKey:    "data-token",
		CollectionKey:   "collection-token",
		AdminKey:        "admin-token",
		DatabaseURL:     testAdminDSN(),
	}

	return platformhttp.NewRouter(cfg, platformhttp.Dependencies{DB: db})
}

func createProject(t *testing.T, handler http.Handler, projectID string) string {
	t.Helper()

	payload := map[string]string{
		"project_id": projectID,
		"name":       projectID,
	}

	resp := controlPlaneRequest(t, handler, http.MethodPost, "/projects", payload)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode create project response: %v", err)
	}

	return body.ProjectID
}

func initWorkspaceTemplate(t *testing.T, handler http.Handler, projectID string, payload map[string]any) {
	t.Helper()

	resp := controlPlaneRequest(t, handler, http.MethodPost, "/projects/"+projectID+"/workspace-template:init", payload)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func getCurrentPolicyVersion(t *testing.T, handler http.Handler, projectID string) currentPolicyVersion {
	t.Helper()

	resp := controlPlaneRequest(t, handler, http.MethodGet, "/projects/"+projectID+"/policy-version/current", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body currentPolicyVersion
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode current policy version response: %v", err)
	}

	return body
}

func controlPlaneRequest(t *testing.T, handler http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Authorization", "Bearer control-token")
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

type currentPolicyVersion struct {
	ProjectID       string `json:"project_id"`
	PolicyVersionID string `json:"policy_version_id"`
	Status          string `json:"status"`
}

func sampleTemplate() map[string]any {
	return map[string]any{
		"version": 1,
		"workspace_template": map[string]any{
			"name":        "telecom-room-project",
			"description": "机房工程项目工作区模板",
			"defaults": map[string]any{
				"sync_mode":      "auto",
				"version_policy": "snapshot",
				"lock_policy":    "none",
				"content_type":   "mixed",
			},
			"nodes": []map[string]any{
				{
					"id":      "survey",
					"name":    "工勘",
					"path":    "/workspace/工勘",
					"type":    "directory",
					"purpose": "存放工勘阶段共享资料",
					"policies": map[string]any{
						"content_type":   "mixed",
						"sync_mode":      "auto",
						"version_policy": "snapshot",
						"lock_policy":    "advisory",
					},
					"children": []map[string]any{
						{
							"id":      "survey-structured",
							"name":    "结构化数据",
							"path":    "/workspace/工勘/结构化数据",
							"type":    "directory",
							"purpose": "存放结构化后的工勘数据",
							"policies": map[string]any{
								"content_type":   "structured_text",
								"sync_mode":      "auto",
								"version_policy": "commit_dag",
								"lock_policy":    "none",
							},
						},
					},
				},
			},
		},
	}
}