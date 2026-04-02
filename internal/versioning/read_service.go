package versioning

import (
	"context"
	"errors"
	"strings"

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

func NewReadService(db *pgxpool.Pool) ReadService {
	return ReadService{db: db}
}

func (s ReadService) GetByPath(ctx context.Context, projectID, filePath, snapshotID string) (*FileRecord, error) {
	projectID = strings.TrimSpace(projectID)
	filePath = strings.TrimSpace(filePath)
	if projectID == "" || filePath == "" {
		return nil, errors.New("project_id and path are required")
	}

	if snapshotID == "" {
		if err := s.db.QueryRow(ctx, `
			select current_snapshot_id
			from project_heads
			where project_id = $1
		`, projectID).Scan(&snapshotID); err != nil {
			return nil, err
		}
	}

	record := &FileRecord{}
	err := s.db.QueryRow(ctx, `
		select pn.path, pn.logical_file_id, pn.file_version_id, fv.content_ref, pn.snapshot_id
		from path_nodes pn
		join file_versions fv on fv.file_version_id = pn.file_version_id
		where pn.snapshot_id = $1 and pn.path = $2 and pn.entry_type = 'file'
	`, snapshotID, filePath).Scan(&record.Path, &record.LogicalFileID, &record.FileVersionID, &record.ContentRef, &record.SnapshotID)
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
