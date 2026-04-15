package versioning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minghao/project-filesystem-platform/internal/outbox"
	platformdb "github.com/minghao/project-filesystem-platform/internal/platform/db"
	workspacepolicy "github.com/minghao/project-filesystem-platform/internal/workspace/policy"
)

var versionCounter uint64

type CommitService struct {
	db *pgxpool.Pool
}

func NewCommitService(db *pgxpool.Pool) CommitService {
	return CommitService{db: db}
}

func (s CommitService) Commit(ctx context.Context, projectID string, req CommitRequest) (*CommitResult, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, errors.New("project_id is required")
	}
	if strings.TrimSpace(req.BaseSnapshotID) == "" {
		return nil, errors.New("base_snapshot_id is required")
	}
	if len(req.Operations) == 0 {
		return nil, errors.New("at least one operation is required")
	}

	result := &CommitResult{
		ResultSnapshotID: nextVersionID("snap"),
		ChangeSetID:      nextVersionID("chg"),
	}

	err := platformdb.WithTx(ctx, s.db, func(tx pgx.Tx) error {
		var currentSnapshotID, currentPolicyVersionID string
		if err := tx.QueryRow(ctx, `
			select current_snapshot_id, current_policy_version_id
			from project_heads
			where project_id = $1
		`, projectID).Scan(&currentSnapshotID, &currentPolicyVersionID); err != nil {
			return err
		}

		if currentSnapshotID != req.BaseSnapshotID {
			return ConflictError{
				ProjectID:         projectID,
				BaseSnapshotID:    req.BaseSnapshotID,
				CurrentSnapshotID: currentSnapshotID,
				Message:           "conflict detected; commit rejected",
			}
		}

		touchedPaths := make([]string, 0, len(req.Operations))
		operationsJSON, err := json.Marshal(req.Operations)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into workspace_snapshots (
				snapshot_id, project_id, parent_snapshot_id, root_tree_ref, policy_version_id,
				created_by_user, created_by_agent, change_set_id
			) values ($1, $2, $3, $4, $5, $6, $7, $8)
		`, result.ResultSnapshotID, projectID, currentSnapshotID, "/workspace", currentPolicyVersionID, req.AuthorUser, req.AuthorAgent, result.ChangeSetID); err != nil {
			return err
		}

		for _, op := range req.Operations {
			if op.Op != "update_file" {
				return fmt.Errorf("unsupported operation %q", op.Op)
			}

			touchedPaths = append(touchedPaths, op.Path)

			var checksum, contentType string
			var size int64
			if err := tx.QueryRow(ctx, `
				select checksum, content_type, size_bytes
				from content_objects
				where content_ref = $1
			`, op.ContentRef).Scan(&checksum, &contentType, &size); err != nil {
				return err
			}

			var logicalFileID, previousFileVersionID string
			var aclJSON, policyJSON []byte
			err := tx.QueryRow(ctx, `
				select logical_file_id, coalesce(file_version_id, ''), acl, effective_policy
				from path_nodes
				where snapshot_id = $1 and path = $2
			`, currentSnapshotID, op.Path).Scan(&logicalFileID, &previousFileVersionID, &aclJSON, &policyJSON)
			if err != nil {
				if !errors.Is(err, pgx.ErrNoRows) {
					return err
				}

				parentPath := path.Dir(op.Path)
				if parentPath == "." {
					parentPath = "/"
				}
				if err := tx.QueryRow(ctx, `
					select acl, effective_policy
					from path_nodes
					where snapshot_id = $1 and path = $2
				`, currentSnapshotID, parentPath).Scan(&aclJSON, &policyJSON); err != nil {
					return err
				}

				logicalFileID = nextVersionID("lf")
				if _, err := tx.Exec(ctx, `
					insert into logical_files (logical_file_id, project_id, current_path_hint, created_by_user, created_by_agent)
					values ($1, $2, $3, $4, $5)
				`, logicalFileID, projectID, op.Path, req.AuthorUser, req.AuthorAgent); err != nil {
					return err
				}
			} else {
				if _, err := tx.Exec(ctx, `
					update logical_files
					set current_path_hint = $2
					where logical_file_id = $1
				`, logicalFileID, op.Path); err != nil {
					return err
				}
			}

			var nodePolicy workspacepolicy.NodePolicy
			if err := json.Unmarshal(policyJSON, &nodePolicy); err != nil {
				return err
			}
			if nodePolicy.LockPolicy == "required" {
				if strings.TrimSpace(op.LockToken) == "" {
					return LockRequiredError{Path: op.Path}
				}

				var valid bool
				if err := tx.QueryRow(ctx, `
					select exists(
						select 1
						from file_locks
						where project_id = $1
						  and path = $2
						  and token = $3
						  and status = 'active'
						  and expires_at > now()
					)
				`, projectID, op.Path, op.LockToken).Scan(&valid); err != nil {
					return err
				}
				if !valid {
					return LockRequiredError{Path: op.Path}
				}
			}

			var versionIndex int
			if err := tx.QueryRow(ctx, `
				select coalesce(max(version_index), 0) + 1
				from file_versions
				where logical_file_id = $1
			`, logicalFileID).Scan(&versionIndex); err != nil {
				return err
			}

			fileVersionID := nextVersionID("fv")
			if _, err := tx.Exec(ctx, `
				insert into file_versions (
					file_version_id, logical_file_id, parent_file_version_id, content_ref,
					checksum, content_type, size_bytes, version_index,
					created_by_user, created_by_agent, change_set_id
				) values ($1, $2, nullif($3, ''), $4, $5, $6, $7, $8, $9, $10, $11)
			`, fileVersionID, logicalFileID, previousFileVersionID, op.ContentRef, checksum, contentType, size, versionIndex, req.AuthorUser, req.AuthorAgent, result.ChangeSetID); err != nil {
				return err
			}

			if _, err := tx.Exec(ctx, `
				insert into path_nodes (
					snapshot_id, path, parent_path, entry_type, logical_file_id,
					file_version_id, acl, effective_policy
				) values ($1, $2, $3, 'file', $4, $5, $6::jsonb, $7::jsonb)
			`, result.ResultSnapshotID, op.Path, path.Dir(op.Path), logicalFileID, fileVersionID, aclJSON, policyJSON); err != nil {
				return err
			}
		}

		if _, err := tx.Exec(ctx, `
			insert into path_nodes (
				snapshot_id, path, parent_path, entry_type, logical_file_id, file_version_id, acl, effective_policy
			)
			select $1, path, parent_path, entry_type, logical_file_id, file_version_id, acl, effective_policy
			from path_nodes
			where snapshot_id = $2 and not (path = any($3))
		`, result.ResultSnapshotID, currentSnapshotID, touchedPaths); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			insert into change_sets (
				change_set_id, project_id, base_snapshot_id, result_snapshot_id, author_user, author_agent, message, operations
			) values ($1, $2, $3, $4, $5, $6, $7, $8::jsonb)
		`, result.ChangeSetID, projectID, req.BaseSnapshotID, result.ResultSnapshotID, req.AuthorUser, req.AuthorAgent, req.Message, operationsJSON); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			update project_heads
			set current_snapshot_id = $2, updated_at = now()
			where project_id = $1
		`, projectID, result.ResultSnapshotID); err != nil {
			return err
		}

		if err := outbox.Publish(ctx, tx, projectID, "workspace_commit_logged", map[string]any{
			"change_set_id":      result.ChangeSetID,
			"result_snapshot_id": result.ResultSnapshotID,
			"message":            req.Message,
		}); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func nextVersionID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), atomic.AddUint64(&versionCounter, 1))
}