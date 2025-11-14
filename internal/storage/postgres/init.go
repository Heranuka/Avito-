package postgres

import (
	"avito_task/internal/config"
	"avito_task/pkg/e"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	Pool  *pgxpool.Pool
	Users *UserStorage
	Teams *TeamStorage
	PRs   *PRStorage
	Asg   *PRReviewerStorage
}

func NewPostgres(ctx context.Context, cfg *config.Config) (*Postgres, error) {
	connectLink := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Database,
		cfg.Postgres.SSLMode,
	)

	config, err := pgxpool.ParseConfig(connectLink)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return &Postgres{
		Users: &UserStorage{pool: pool},
		Teams: &TeamStorage{pool: pool},
		PRs:   &PRStorage{pool: pool},
		Asg:   &PRReviewerStorage{pool: pool},
		Pool:  pool,
	}, nil
}

func (db *Postgres) Close() {
	db.Pool.Close()
}

func mapPgErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return e.ErrConflict
		case "23503":
			return e.ErrNotFound
		case "23502":
			return e.ErrInvalid
		}
	}
	return err
}
