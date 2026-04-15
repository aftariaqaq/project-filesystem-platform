package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type SkillsRepo struct {
	db *pgxpool.Pool
}

func NewSkillsRepo(db *pgxpool.Pool) SkillsRepo {
	return SkillsRepo{db: db}
}