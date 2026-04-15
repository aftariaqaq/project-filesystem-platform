package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	platformconfig "github.com/minghao/project-filesystem-platform/internal/platform/config"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
	platformhttp "github.com/minghao/project-filesystem-platform/internal/platform/http"
)

var e2eDBCounter uint64

func TestProjectHappyPath(t *testing.T) {
	env := newE2EEnv(t)

	projectID := createProject(t, env.Handler, "demo")
	initWorkspaceTemplate(t, env.Handler, projectID, sampleTemplate())
	contentRef := uploadObject(t, env.Handler, projectID, []byte(`{"site":"A"}`))
	commitUpdate(t, env.Handler, projectID, contentRef, currentSnapshotID(t, env.DB, projectID))
	file := getFileByPath(t, env.Handler, projectID, "/workspace/工勘/结构化数据/site-A.json")
	if file.Path != "/workspace/工勘/结构化数据/site-A.json" {
		t.Fatalf("unexpected file path %s", file.Path)
	}

	submission := submitSkill(t, env.Handler, projectID, sampleSkillManifest("ls-e2e", "tree-sha256:e2e"))
	if !submission.Accepted {
		t.Fatal("expected accepted skill submission")
	}
}

type e2eEnv struct {
	DB      *pgxpool.Pool
	Handler http.Handler
}

type commitResponse struct {
	ResultSnapshotID string `json:"result_snapshot_id"`
}

type fileByPathResponse struct {
	Path string `json:"path"`
}

type skillSubmissionResponse struct {
	SubmissionID string `json:"submission_id"`
	Accepted     bool   `json:"accepted"`
}

func newE2EEnv(t *testing.T) e2eEnv {
	t.Helper()

	db := newTestDB(t)
	applyMigrations(t, db)

	cfg := platformconfig.Config{
		APIAddr:         "127.0.0.1:0",
		ControlPlaneKey: "control-token",
		DataPlaneKey:    "data-token",
		CollectionKey:   "collection-token",
		AdminKey:        "admin-token",
	}

	return e2eEnv{
		DB:      db,
		Handler: platformhttp.NewRouter(cfg, platformhttp.Dependencies{DB: db}),
	}
}

func newTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx := context.Background()
	adminDB, err := platformdb.Open(ctx, testAdminDSN())
	if err != nil {
		t.Fatalf("open admin db: %v", err)
	}
	t.Cleanup(adminDB.Close)

	dbName := fmt.Sprintf("platform_e2e_%d_%d", time.Now().UnixNano(), atomic.AddUint64(&e2eDBCounter, 1))
	if _, err := adminDB.Exec(ctx, "create database "+dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}

	db, err := platformdb.Open(ctx, testDatabaseDSN(dbName))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
		if _, err := adminDB.Exec(ctx, "drop database if exists "+dbName+" with (force)"); err != nil {
			t.Fatalf("drop database: %v", err)
		}
	})

	return db
}

func applyMigrations(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		if _, err := db.Exec(context.Background(), string(content)); err != nil {
			t.Fatalf("apply migration %s: %v", path, err)
		}
	}
}

func createProject(t *testing.T, handler http.Handler, projectID string) string {
	t.Helper()

	resp := request(t, handler, http.MethodPost, "/projects", "control-token", map[string]any{
		"project_id": projectID,
		"name":       projectID,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}
	return projectID
}

func initWorkspaceTemplate(t *testing.T, handler http.Handler, projectID string, payload map[string]any) {
	t.Helper()

	resp := request(t, handler, http.MethodPost, "/projects/"+projectID+"/workspace-template:init", "control-token", payload)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func uploadObject(t *testing.T, handler http.Handler, projectID string, content []byte) string {
	t.Helper()

	resp := request(t, handler, http.MethodPost, "/projects/"+projectID+"/content-objects", "data-token", map[string]any{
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
		t.Fatalf("decode content response: %v", err)
	}
	return body.ContentRef
}

func commitUpdate(t *testing.T, handler http.Handler, projectID, contentRef, snapshotID string) commitResponse {
	t.Helper()

	resp := request(t, handler, http.MethodPost, "/projects/"+projectID+"/commits", "data-token", map[string]any{
		"base_snapshot_id": snapshotID,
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
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body commitResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode commit response: %v", err)
	}
	return body
}

func getFileByPath(t *testing.T, handler http.Handler, projectID, filePath string) fileByPathResponse {
	t.Helper()

	resp := request(t, handler, http.MethodGet, "/projects/"+projectID+"/files/by-path?path="+filePath, "data-token", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body fileByPathResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode file response: %v", err)
	}
	return body
}

func submitSkill(t *testing.T, handler http.Handler, projectID string, payload map[string]any) skillSubmissionResponse {
	t.Helper()

	resp := request(t, handler, http.MethodPost, "/projects/"+projectID+"/skills/submissions", "collection-token", payload)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}

	var body skillSubmissionResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode skill response: %v", err)
	}
	return body
}

func currentSnapshotID(t *testing.T, db *pgxpool.Pool, projectID string) string {
	t.Helper()

	var snapshotID string
	if err := db.QueryRow(context.Background(), `
		select current_snapshot_id
		from project_heads
		where project_id = $1
	`, projectID).Scan(&snapshotID); err != nil {
		t.Fatalf("query current snapshot: %v", err)
	}
	return snapshotID
}

func request(t *testing.T, handler http.Handler, method, path, token string, payload any) *httptest.ResponseRecorder {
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
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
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

func testAdminDSN() string {
	if value := os.Getenv("PLATFORM_TEST_ADMIN_DSN"); value != "" {
		return value
	}
	return "postgres://platform:platform@127.0.0.1:9425/postgres?sslmode=disable"
}

func testDatabaseDSN(dbName string) string {
	if template := os.Getenv("PLATFORM_TEST_DATABASE_DSN_TEMPLATE"); template != "" {
		return fmt.Sprintf(template, dbName)
	}
	return fmt.Sprintf("postgres://platform:platform@127.0.0.1:9425/%s?sslmode=disable", dbName)
}