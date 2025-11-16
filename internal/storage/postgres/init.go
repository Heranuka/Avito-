package postgres

import (
	"avito_task/internal/config"
	txmanager "avito_task/internal/service/txManager"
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
	Tx    *txmanager.TxManager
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
		Users: NewUserStorage(pool),
		Teams: NewTeamStorage(pool),
		PRs:   NewPRStorage(pool),
		Asg:   NewPRReviewerStorage(pool),
		Pool:  pool,
	}, nil
}

func (p *Postgres) Close() error {
	p.Pool.Close()
	return nil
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
