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

type PRStorage struct {
	pool *pgxpool.Pool
}

func NewPRStorage(pool *pgxpool.Pool) *PRStorage {
	return &PRStorage{
		pool: pool,
	}
}

// Create добавляет новый PullRequest в БД, возвращает созданный объект
func (s *PRStorage) Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	const query = `
        INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at, merged_at)
        VALUES ($1, $2, $3, $4, NOW(), NULL)
        RETURNING pull_request_id, pull_request_name, author_id, status, created_at, merged_at
    `
	var out domain.PullRequest
	err := s.pool.QueryRow(ctx, query,
		pr.PullRequestId, pr.PullRequestName, pr.AuthorId, pr.Status,
	).Scan(
		&out.PullRequestId,
		&out.PullRequestName,
		&out.AuthorId,
		&out.Status,
		&out.CreatedAt,
		&out.MergedAt,
	)
	if err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Create", err)
	}
	return out, nil
}

// Get получает PullRequest по ID
func (s *PRStorage) Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	const query = `
        SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
        FROM pull_requests
        WHERE pull_request_id = $1
    `
	var pr domain.PullRequest
	err := s.pool.QueryRow(ctx, query, id).
		Scan(
			&pr.PullRequestId,
			&pr.PullRequestName,
			&pr.AuthorId,
			&pr.Status,
			&pr.CreatedAt,
			&pr.MergedAt,
		)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PullRequest{}, e.ErrNotFound
		}
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Get", err)
	}
	return pr, nil
}

// Update изменяет существующий PullRequest
func (s *PRStorage) Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	const query = `
        UPDATE pull_requests
        SET pull_request_name = $2, status = $3, merged_at = $4
        WHERE pull_request_id = $1
        RETURNING pull_request_id, pull_request_name, author_id, status, created_at, merged_at
    `
	var out domain.PullRequest
	err := s.pool.QueryRow(ctx, query,
		pr.PullRequestId, pr.PullRequestName, pr.Status, pr.MergedAt,
	).Scan(
		&out.PullRequestId,
		&out.PullRequestName,
		&out.AuthorId,
		&out.Status,
		&out.CreatedAt,
		&out.MergedAt,
	)
	if err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Update", err)
	}
	return out, nil
}

// Merge меняет статус PullRequest на MERGED (идемпотентно)
func (s *PRStorage) Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/begin", err)
	}
	defer tx.Rollback(ctx)

	var pr domain.PullRequest
	err = tx.QueryRow(ctx, `
        SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
        FROM pull_requests WHERE pull_request_id = $1 FOR UPDATE
    `, id).Scan(
		&pr.PullRequestId,
		&pr.PullRequestName,
		&pr.AuthorId,
		&pr.Status,
		&pr.CreatedAt,
		&pr.MergedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PullRequest{}, e.ErrNotFound
		}
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/select", err)
	}

	if pr.Status == "MERGED" {
		if err := tx.Commit(ctx); err != nil {
			return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/commit", err)
		}
		return pr, nil
	}

	err = tx.QueryRow(ctx, `
        UPDATE pull_requests
        SET status = 'MERGED', merged_at = NOW()
        WHERE pull_request_id = $1
        RETURNING pull_request_id, pull_request_name, author_id, status, created_at, merged_at
    `, id).Scan(
		&pr.PullRequestId,
		&pr.PullRequestName,
		&pr.AuthorId,
		&pr.Status,
		&pr.CreatedAt,
		&pr.MergedAt,
	)
	if err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/update", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/commit", err)
	}
	return pr, nil
}
