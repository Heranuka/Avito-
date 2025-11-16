package postgres

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TeamStorage struct {
	pool *pgxpool.Pool
}

func NewTeamStorage(pool *pgxpool.Pool) *TeamStorage {
	return &TeamStorage{
		pool: pool,
	}
}

// Get возвращает команду по уникальному имени (team_name - ключ строки)
func (s *TeamStorage) Get(ctx context.Context, teamName string) (domain.Team, error) {
	const query = `SELECT team_name FROM teams WHERE team_name = $1`
	var team domain.Team
	err := s.pool.QueryRow(ctx, query, teamName).Scan(&team.TeamName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Team{}, e.ErrNotFound
		}
		return domain.Team{}, e.Wrap("storage/postgres/team.Get", err)
	}
	return team, nil
}

// GetByName полностью дублирует Get, можно убрать, либо оставить если нужен
func (s *TeamStorage) GetByName(ctx context.Context, teamName string) (domain.Team, error) {
	// Можно вызвать Get, чтобы избежать дублирования
	return s.Get(ctx, teamName)
}

// Create создает новую команду, team_name выступает ключом, UUID не нужен
func (s *TeamStorage) Create(ctx context.Context, t domain.Team) (domain.Team, error) {
	const query = `
        INSERT INTO teams (team_name)
        VALUES ($1)
        RETURNING team_name
    `
	var out domain.Team
	err := s.pool.QueryRow(ctx, query, t.TeamName).Scan(&out.TeamName)
	if err != nil {
		return domain.Team{}, e.Wrap("storage/postgres/team.Create", err)
	}
	return out, nil
}
