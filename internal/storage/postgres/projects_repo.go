package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type ProjectsRepo struct {
	db *pgxpool.Pool
}

func NewProjectsRepo(db *pgxpool.Pool) ProjectsRepo {
	return ProjectsRepo{db: db}
}