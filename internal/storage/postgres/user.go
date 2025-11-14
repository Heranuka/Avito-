package postgres

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStorage struct{ pool *pgxpool.Pool }

func (s *UserStorage) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	query := `SELECT id, name, is_active, team_id, created_at, updated_at FROM users WHERE id = $1`
	var user domain.User
	err := s.pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Name, &user.IsActive, &user.TeamID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, e.ErrNotFound
		}
		return domain.User{}, e.Wrap("storage/postgres/user.go/Get", err)
	}
	return user, nil
}

func (s *UserStorage) ListActiveByTeam(ctx context.Context, teamID uuid.UUID) ([]*domain.User, error) {
	rows, err := s.pool.Query(ctx, `
        SELECT id, name, is_active, team_id, created_at, updated_at
        FROM users
        WHERE team_id = $1 AND is_active = TRUE
        ORDER BY name ASC
    `, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.User, 0, 8)
	for rows.Next() {
		var (
			id        uuid.UUID
			name      string
			isActive  bool
			teamIDVal uuid.UUID
			createdAt time.Time
			updatedAt time.Time
		)
		if err := rows.Scan(&id, &name, &isActive, &teamIDVal, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		out = append(out, &domain.User{
			ID:        id,
			Name:      name,
			IsActive:  isActive,
			TeamID:    teamIDVal,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *UserStorage) Create(ctx context.Context, u domain.User) (domain.User, error) {
	query := `
		INSERT INTO users (id, name, is_active, team_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, is_active, team_id, created_at, updated_at
	`
	var id = uuid.New()

	var out domain.User
	if err := s.pool.
		QueryRow(ctx, query, id, u.Name, u.IsActive, u.TeamID).
		Scan(&out.ID, &out.Name, &out.IsActive, &out.TeamID, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return domain.User{}, e.Wrap("storage/postgres/user.go/Create", err)
	}
	return out, nil
}
