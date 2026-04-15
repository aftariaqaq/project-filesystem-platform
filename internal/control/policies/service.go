package policies

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	db *pgxpool.Pool
}

type CurrentPolicyVersion struct {
	ProjectID       string `json:"project_id"`
	PolicyVersionID string `json:"policy_version_id"`
	Status          string `json:"status"`
}

func NewService(db *pgxpool.Pool) Service {
	return Service{db: db}
}

func (s Service) GetCurrent(ctx context.Context, projectID string) (*CurrentPolicyVersion, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, errors.New("project_id is required")
	}

	result := &CurrentPolicyVersion{}
	err := s.db.QueryRow(ctx, `
		select ph.project_id, ph.current_policy_version_id, pv.status
		from project_heads ph
		join policy_versions pv on pv.policy_version_id = ph.current_policy_version_id
		where ph.project_id = $1
	`, projectID).Scan(&result.ProjectID, &result.PolicyVersionID, &result.Status)
	if err != nil {
		return nil, err
	}

	return result, nil
}