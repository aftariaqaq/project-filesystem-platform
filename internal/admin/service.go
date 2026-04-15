package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var exceptionCounter uint64

type Service struct {
	db *pgxpool.Pool
}

type ExceptionACLRequest struct {
	Path        string   `json:"path"`
	SubjectType string   `json:"subject_type"`
	Subject     string   `json:"subject"`
	Permissions []string `json:"permissions"`
	Effect      string   `json:"effect"`
	Reason      string   `json:"reason"`
}

type ExceptionACL struct {
	ExceptionACLID string `json:"exception_acl_id"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) ForceReleaseLock(ctx context.Context, projectID, lockID string) error {
	result, err := s.db.Exec(ctx, `
		update file_locks
		set status = 'released', released_at = now()
		where project_id = $1 and lock_id = $2 and status = 'active'
	`, projectID, lockID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("lock not found")
	}
	return nil
}

func (s Service) CreateExceptionACL(ctx context.Context, projectID string, req ExceptionACLRequest) (*ExceptionACL, error) {
	if strings.TrimSpace(projectID) == "" || strings.TrimSpace(req.Path) == "" || strings.TrimSpace(req.Subject) == "" {
		return nil, errors.New("project_id, path, and subject are required")
	}

	result := &ExceptionACL{
		ExceptionACLID: fmt.Sprintf("eacl-%d-%d", time.Now().UnixNano(), atomic.AddUint64(&exceptionCounter, 1)),
	}
	_, err := s.db.Exec(ctx, `
		insert into exception_acls (
			exception_acl_id, project_id, path, subject_type, subject, permissions, effect, reason
		) values ($1, $2, $3, $4, $5, $6, $7, $8)
	`, result.ExceptionACLID, projectID, req.Path, req.SubjectType, req.Subject, req.Permissions, req.Effect, req.Reason)
	if err != nil {
		return nil, err
	}

	return result, nil
}