package templates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
)

var idCounter uint64

type Service struct {
	db *pgxpool.Pool
}

type InitResult struct {
	TemplateID      string `json:"template_id"`
	SnapshotID      string `json:"snapshot_id"`
	PolicyVersionID string `json:"policy_version_id"`
}

type WorkspaceTemplateEnvelope struct {
	Version           int               `json:"version"`
	WorkspaceTemplate WorkspaceTemplate `json:"workspace_template"`
}

type WorkspaceTemplate struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Defaults    NodePolicy `json:"defaults"`
	Nodes       []Node     `json:"nodes"`
}

type Node struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Path       string     `json:"path"`
	Type       string     `json:"type"`
	Purpose    string     `json:"purpose"`
	OwnerRoles []string   `json:"owner_roles"`
	ACL        []ACLEntry `json:"acl"`
	Policies   NodePolicy `json:"policies"`
	Children   []Node     `json:"children"`
}

type ACLEntry struct {
	SubjectType string   `json:"subject_type"`
	Subject     string   `json:"subject"`
	Permissions []string `json:"permissions"`
}

type NodePolicy struct {
	ContentType   string `json:"content_type"`
	SyncMode      string `json:"sync_mode"`
	VersionPolicy string `json:"version_policy"`
	LockPolicy    string `json:"lock_policy"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) ApplyInitialTemplate(ctx context.Context, projectID string, tpl WorkspaceTemplateEnvelope) (*InitResult, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, errors.New("project_id is required")
	}
	if err := validateTemplate(tpl); err != nil {
		return nil, err
	}

	result := &InitResult{
		TemplateID:      nextID("tpl"),
		SnapshotID:      nextID("snap"),
		PolicyVersionID: nextID("pv"),
	}

	templateJSON, err := json.Marshal(tpl)
	if err != nil {
		return nil, err
	}

	nodes := flattenNodes(tpl.WorkspaceTemplate.Defaults, tpl.WorkspaceTemplate.Nodes, "")

	err = platformdb.WithTx(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into workspace_templates (template_id, project_id, template_name, template_body)
			values ($1, $2, $3, $4::jsonb)
		`, result.TemplateID, projectID, tpl.WorkspaceTemplate.Name, templateJSON); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into policy_versions (policy_version_id, project_id, status, snapshot, effective_from, created_by)
			values ($1, $2, 'effective', $3::jsonb, now(), 'system')
		`, result.PolicyVersionID, projectID, templateJSON); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into workspace_snapshots (snapshot_id, project_id, root_tree_ref, policy_version_id)
			values ($1, $2, $3, $4)
		`, result.SnapshotID, projectID, "/workspace", result.PolicyVersionID); err != nil {
			return err
		}

		for _, node := range nodes {
			aclJSON, err := json.Marshal(node.ACL)
			if err != nil {
				return err
			}
			policyJSON, err := json.Marshal(node.EffectivePolicy)
			if err != nil {
				return err
			}

			if _, err := tx.Exec(ctx, `
				insert into path_nodes (snapshot_id, path, parent_path, entry_type, acl, effective_policy)
				values ($1, $2, $3, $4, $5::jsonb, $6::jsonb)
			`, result.SnapshotID, node.Path, node.ParentPath, node.EntryType, aclJSON, policyJSON); err != nil {
				return err
			}
		}

		if _, err := tx.Exec(ctx, `
			update project_heads
			set current_snapshot_id = $2,
			    current_policy_version_id = $3,
			    updated_at = now()
			where project_id = $1
		`, projectID, result.SnapshotID, result.PolicyVersionID); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

type materializedNode struct {
	Path            string
	ParentPath      string
	EntryType       string
	ACL             []ACLEntry
	EffectivePolicy NodePolicy
}

func flattenNodes(defaults NodePolicy, nodes []Node, parentPath string) []materializedNode {
	var result []materializedNode
	for _, node := range nodes {
		effective := mergePolicy(defaults, node.Policies)
		parent := parentPath
		if parent == "" {
			parent = path.Dir(node.Path)
			if parent == "." {
				parent = "/"
			}
		}

		result = append(result, materializedNode{
			Path:            node.Path,
			ParentPath:      parent,
			EntryType:       node.Type,
			ACL:             node.ACL,
			EffectivePolicy: effective,
		})

		result = append(result, flattenNodes(effective, node.Children, node.Path)...)
	}
	return result
}

func mergePolicy(defaults, override NodePolicy) NodePolicy {
	result := defaults
	if override.ContentType != "" {
		result.ContentType = override.ContentType
	}
	if override.SyncMode != "" {
		result.SyncMode = override.SyncMode
	}
	if override.VersionPolicy != "" {
		result.VersionPolicy = override.VersionPolicy
	}
	if override.LockPolicy != "" {
		result.LockPolicy = override.LockPolicy
	}
	return result
}

func validateTemplate(tpl WorkspaceTemplateEnvelope) error {
	seenIDs := map[string]struct{}{}
	seenPaths := map[string]struct{}{}

	var walk func(nodes []Node, parentPath string) error
	walk = func(nodes []Node, parentPath string) error {
		for _, node := range nodes {
			if strings.TrimSpace(node.ID) == "" || strings.TrimSpace(node.Name) == "" {
				return errors.New("node id and name are required")
			}
			if node.Type != "directory" {
				return fmt.Errorf("unsupported node type %q", node.Type)
			}
			if !strings.HasPrefix(node.Path, "/workspace/") {
				return fmt.Errorf("path %q must stay within /workspace", node.Path)
			}
			if _, ok := seenIDs[node.ID]; ok {
				return fmt.Errorf("duplicate node id %q", node.ID)
			}
			if _, ok := seenPaths[node.Path]; ok {
				return fmt.Errorf("duplicate node path %q", node.Path)
			}
			if parentPath != "" && !strings.HasPrefix(node.Path, parentPath+"/") {
				return fmt.Errorf("path %q must be nested under %q", node.Path, parentPath)
			}
			if node.Policies.ContentType != "" && !slices.Contains([]string{"structured_text", "binary_mixed", "mixed"}, node.Policies.ContentType) {
				return fmt.Errorf("invalid content_type %q", node.Policies.ContentType)
			}
			if node.Policies.SyncMode != "" && !slices.Contains([]string{"auto", "manual", "scheduled"}, node.Policies.SyncMode) {
				return fmt.Errorf("invalid sync_mode %q", node.Policies.SyncMode)
			}
			if node.Policies.VersionPolicy != "" && !slices.Contains([]string{"commit_dag", "object_versioned", "snapshot", "hybrid"}, node.Policies.VersionPolicy) {
				return fmt.Errorf("invalid version_policy %q", node.Policies.VersionPolicy)
			}
			if node.Policies.LockPolicy != "" && !slices.Contains([]string{"none", "advisory", "required"}, node.Policies.LockPolicy) {
				return fmt.Errorf("invalid lock_policy %q", node.Policies.LockPolicy)
			}

			seenIDs[node.ID] = struct{}{}
			seenPaths[node.Path] = struct{}{}

			if err := walk(node.Children, node.Path); err != nil {
				return err
			}
		}
		return nil
	}

	return walk(tpl.WorkspaceTemplate.Nodes, "")
}

func nextID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), atomic.AddUint64(&idCounter, 1))
}
