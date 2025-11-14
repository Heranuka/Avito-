package postgres

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TeamStorage struct{ pool *pgxpool.Pool }

func (s *TeamStorage) Get(ctx context.Context, id uuid.UUID) (domain.Team, error) {
	query := `SELECT id, name, created_at FROM teams WHERE id = $1`
	var team domain.Team
	err := s.pool.QueryRow(ctx, query, id).Scan(&team.ID, &team.Name, &team.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Team{}, e.ErrNotFound
		}
		return domain.Team{}, e.Wrap("storage/postgres/team.go/Get", err)
	}
	return team, nil
}

func (s *TeamStorage) GetByName(ctx context.Context, name string) (domain.Team, error) {
	query := `SELECT id, name, created_at FROM teams  WHERE name = $1`
	var team domain.Team
	err := s.pool.QueryRow(ctx, query, name).Scan(&team.ID, &team.Name, &team.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Team{}, e.ErrNotFound
		}
		return domain.Team{}, e.Wrap("storage/postgres/team.go/GetByName", err)
	}
	return team, nil
}
func (s *TeamStorage) Create(ctx context.Context, t domain.Team) (domain.Team, error) {
	query := `
		INSERT INTO teams (id, name)
		VALUES ($1, $2)
		RETURNING id, name, created_at
	`
	id := uuid.New() // оставь [web:604]

	var out domain.Team
	if err := s.pool.QueryRow(ctx, query, id, t.Name).
		Scan(&out.ID, &out.Name, &out.CreatedAt); err != nil {
		return domain.Team{}, e.Wrap("storage/postgres/team.go/Create", err) // [web:604]
	}

	return out, nil
}
