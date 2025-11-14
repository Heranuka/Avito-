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

type PRStorage struct{ pool *pgxpool.Pool }

func (s *PRStorage) Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	query := `
		INSERT INTO pull_requests (id, title, author_id, status, need_more_reviewers)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, author_id, status, need_more_reviewers, created_at, updated_at
	`
	id := uuid.New()
	var out domain.PullRequest
	if err := s.pool.QueryRow(ctx, query,
		id, pr.Title, pr.AuthorID, pr.Status, pr.NeedMoreReviewers,
	).Scan(&out.ID, &out.Title, &out.AuthorID, &out.Status, &out.NeedMoreReviewers, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/poolRequest.go/Create", err)
	}
	return out, nil
}
func (s *PRStorage) Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	const query = `
      SELECT id, title, author_id, status, need_more_reviewers, created_at, updated_at
      FROM pull_requests WHERE id = $1
    `
	var pr domain.PullRequest
	err := s.pool.QueryRow(ctx, query, id).
		Scan(&pr.ID, &pr.Title, &pr.AuthorID, &pr.Status, &pr.NeedMoreReviewers, &pr.CreatedAt, &pr.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PullRequest{}, e.ErrNotFound
		}
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Get", err)
	}
	return pr, nil
}

func (s *PRStorage) Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	q := Q(s.pool, ctx)
	var out domain.PullRequest
	err := q.QueryRow(ctx, `
        UPDATE pull_requests
        SET title = $2, need_more_reviewers = $3, updated_at = now()
        WHERE id = $1
        RETURNING id, title, author_id, status, need_more_reviewers, created_at, updated_at
    `, pr.ID, pr.Title, pr.NeedMoreReviewers).
		Scan(&out.ID, &out.Title, &out.AuthorID, &out.Status, &out.NeedMoreReviewers, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/poolRequest.go/Update", err)
	}
	return out, nil
}

func (s *PRStorage) Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/begin", err)
	}
	defer tx.Rollback(ctx)

	var pr domain.PullRequest
	err = tx.QueryRow(ctx, `
    SELECT id, title, author_id, status, need_more_reviewers, created_at, updated_at
    FROM pull_requests WHERE id = $1 FOR UPDATE
  `, id).Scan(&pr.ID, &pr.Title, &pr.AuthorID, &pr.Status, &pr.NeedMoreReviewers, &pr.CreatedAt, &pr.UpdatedAt)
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
    SET status='MERGED', updated_at=now()
    WHERE id=$1
    RETURNING id, title, author_id, status, need_more_reviewers, created_at, updated_at
  `, id).Scan(&pr.ID, &pr.Title, &pr.AuthorID, &pr.Status, &pr.NeedMoreReviewers, &pr.CreatedAt, &pr.UpdatedAt)
	if err != nil {
		return domain.PullRequest{}, mapPgErr(e.Wrap("storage/postgres/pull_requests.Merge/update", err))
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.PullRequest{}, e.Wrap("storage/postgres/pull_requests.Merge/commit", err)
	}
	return pr, nil
}
