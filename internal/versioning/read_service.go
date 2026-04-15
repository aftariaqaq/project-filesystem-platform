package versioning

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReadService struct {
	db *pgxpool.Pool
}

type FileRecord struct {
	Path          string `json:"path"`
	LogicalFileID string `json:"logical_file_id"`
	FileVersionID string `json:"file_version_id"`
	ContentRef    string `json:"content_ref"`
	SnapshotID    string `json:"snapshot_id"`
}

type BatchLatestRequest struct {
	Paths []string `json:"paths"`
}

type PathEntry struct {
	Path          string `json:"path"`
	EntryType     string `json:"entry_type"`
	LogicalFileID string `json:"logical_file_id,omitempty"`
	FileVersionID string `json:"file_version_id,omitempty"`
	ContentRef    string `json:"content_ref,omitempty"`
	SnapshotID    string `json:"snapshot_id"`
}

type TreeNode struct {
	Path          string     `json:"path"`
	EntryType     string     `json:"entry_type"`
	LogicalFileID string     `json:"logical_file_id,omitempty"`
	FileVersionID string     `json:"file_version_id,omitempty"`
	ContentRef    string     `json:"content_ref,omitempty"`
	SnapshotID    string     `json:"snapshot_id"`
	Children      []TreeNode `json:"children,omitempty"`
}

type pathEntryRow struct {
	Path          string
	ParentPath    string
	EntryType     string
	LogicalFileID string
	FileVersionID string
	ContentRef    string
	SnapshotID    string
}

func NewReadService(db *pgxpool.Pool) ReadService {
	return ReadService{db: db}
}

func (s ReadService) GetByPath(ctx context.Context, projectID, filePath, snapshotID string) (*FileRecord, error) {
	projectID = strings.TrimSpace(projectID)
	filePath = strings.TrimSpace(filePath)
	if projectID == "" || filePath == "" {
		return nil, errors.New("project_id and path are required")
	}

	resolvedSnapshotID, err := s.resolveSnapshotID(ctx, projectID, snapshotID)
	if err != nil {
		return nil, err
	}

	record := &FileRecord{}
	err = s.db.QueryRow(ctx, `
		select pn.path, pn.logical_file_id, pn.file_version_id, fv.content_ref, pn.snapshot_id
		from path_nodes pn
		join file_versions fv on fv.file_version_id = pn.file_version_id
		where pn.snapshot_id = $1 and pn.path = $2 and pn.entry_type = 'file'
	`, resolvedSnapshotID, filePath).Scan(&record.Path, &record.LogicalFileID, &record.FileVersionID, &record.ContentRef, &record.SnapshotID)
	if err != nil {
		return nil, err
	}

	return record, nil
}

func (s ReadService) History(ctx context.Context, projectID, filePath string) ([]FileRecord, error) {
	current, err := s.GetByPath(ctx, projectID, filePath, "")
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
		select $1, fv.logical_file_id, fv.file_version_id, fv.content_ref, ''
		from file_versions fv
		where fv.logical_file_id = $2
		order by fv.version_index desc
	`, current.Path, current.LogicalFileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []FileRecord
	for rows.Next() {
		var item FileRecord
		if err := rows.Scan(&item.Path, &item.LogicalFileID, &item.FileVersionID, &item.ContentRef, &item.SnapshotID); err != nil {
			return nil, err
		}
		history = append(history, item)
	}
	return history, rows.Err()
}

func (s ReadService) BatchLatest(ctx context.Context, projectID string, paths []string) ([]FileRecord, error) {
	result := make([]FileRecord, 0, len(paths))
	for _, filePath := range paths {
		record, err := s.GetByPath(ctx, projectID, filePath, "")
		if err != nil {
			return nil, err
		}
		result = append(result, *record)
	}
	return result, nil
}

func (s ReadService) ListChildren(ctx context.Context, projectID, dirPath, snapshotID string) ([]PathEntry, error) {
	projectID = strings.TrimSpace(projectID)
	dirPath = strings.TrimSpace(dirPath)
	if projectID == "" || dirPath == "" {
		return nil, errors.New("project_id and path are required")
	}

	resolvedSnapshotID, err := s.resolveSnapshotID(ctx, projectID, snapshotID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
		select pn.path, pn.parent_path, pn.entry_type, coalesce(pn.logical_file_id, ''),
		       coalesce(pn.file_version_id, ''), coalesce(fv.content_ref, ''), pn.snapshot_id
		from path_nodes pn
		left join file_versions fv on fv.file_version_id = pn.file_version_id
		where pn.snapshot_id = $1 and pn.parent_path = $2
		order by pn.path
	`, resolvedSnapshotID, dirPath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []PathEntry
	for rows.Next() {
		var row pathEntryRow
		if err := rows.Scan(&row.Path, &row.ParentPath, &row.EntryType, &row.LogicalFileID, &row.FileVersionID, &row.ContentRef, &row.SnapshotID); err != nil {
			return nil, err
		}
		result = append(result, row.toPathEntry())
	}
	return result, rows.Err()
}

func (s ReadService) Tree(ctx context.Context, projectID, rootPath, snapshotID string) (*TreeNode, error) {
	projectID = strings.TrimSpace(projectID)
	rootPath = strings.TrimSpace(rootPath)
	if projectID == "" || rootPath == "" {
		return nil, errors.New("project_id and path are required")
	}

	resolvedSnapshotID, err := s.resolveSnapshotID(ctx, projectID, snapshotID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
		select pn.path, pn.parent_path, pn.entry_type, coalesce(pn.logical_file_id, ''),
		       coalesce(pn.file_version_id, ''), coalesce(fv.content_ref, ''), pn.snapshot_id
		from path_nodes pn
		left join file_versions fv on fv.file_version_id = pn.file_version_id
		where pn.snapshot_id = $1 and (pn.path = $2 or pn.path like $2 || '/%')
		order by pn.path
	`, resolvedSnapshotID, rootPath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rowsByPath := map[string]pathEntryRow{}
	childrenByParent := map[string][]pathEntryRow{}
	for rows.Next() {
		var row pathEntryRow
		if err := rows.Scan(&row.Path, &row.ParentPath, &row.EntryType, &row.LogicalFileID, &row.FileVersionID, &row.ContentRef, &row.SnapshotID); err != nil {
			return nil, err
		}
		rowsByPath[row.Path] = row
		childrenByParent[row.ParentPath] = append(childrenByParent[row.ParentPath], row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if _, ok := rowsByPath[rootPath]; !ok && len(childrenByParent[rootPath]) == 0 {
		return nil, pgx.ErrNoRows
	}

	root := s.buildTree(rootPath, resolvedSnapshotID, rowsByPath, childrenByParent)
	return &root, nil
}

func (s ReadService) buildTree(rootPath, snapshotID string, rowsByPath map[string]pathEntryRow, childrenByParent map[string][]pathEntryRow) TreeNode {
	root, ok := rowsByPath[rootPath]
	var node TreeNode
	if ok {
		node = root.toTreeNode()
	} else {
		node = TreeNode{
			Path:       rootPath,
			EntryType:  "directory",
			SnapshotID: snapshotID,
		}
	}

	for _, child := range childrenByParent[rootPath] {
		node.Children = append(node.Children, s.buildTree(child.Path, snapshotID, rowsByPath, childrenByParent))
	}

	return node
}

func (s ReadService) resolveSnapshotID(ctx context.Context, projectID, snapshotID string) (string, error) {
	if strings.TrimSpace(snapshotID) != "" {
		return snapshotID, nil
	}

	if err := s.db.QueryRow(ctx, `
		select current_snapshot_id
		from project_heads
		where project_id = $1
	`, projectID).Scan(&snapshotID); err != nil {
		return "", err
	}

	return snapshotID, nil
}

func (r pathEntryRow) toPathEntry() PathEntry {
	return PathEntry{
		Path:          r.Path,
		EntryType:     r.EntryType,
		LogicalFileID: r.LogicalFileID,
		FileVersionID: r.FileVersionID,
		ContentRef:    r.ContentRef,
		SnapshotID:    r.SnapshotID,
	}
}

func (r pathEntryRow) toTreeNode() TreeNode {
	return TreeNode{
		Path:          r.Path,
		EntryType:     r.EntryType,
		LogicalFileID: r.LogicalFileID,
		FileVersionID: r.FileVersionID,
		ContentRef:    r.ContentRef,
		SnapshotID:    r.SnapshotID,
	}
}