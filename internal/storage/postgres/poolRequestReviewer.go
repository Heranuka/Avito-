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

type PRReviewerStorage struct {
	pool *pgxpool.Pool
}

func NewPRReviewerStorage(pool *pgxpool.Pool) *PRReviewerStorage {
	return &PRReviewerStorage{
		pool: pool,
	}
}

func (s *PRReviewerStorage) ListByPR(ctx context.Context, prID uuid.UUID) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
        SELECT reviewer_id
        FROM pr_reviewers
        WHERE pr_id = $1
        ORDER BY created_at ASC
    `, prID)
	if err != nil {
		return nil, e.Wrap("storage/postgres/prreviewer.ListByPR/query", err)
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID uuid.UUID
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, e.Wrap("storage/postgres/prreviewer.ListByPR/scan", err)
		}
		reviewers = append(reviewers, reviewerID.String())
	}
	if err := rows.Err(); err != nil {
		return nil, e.Wrap("storage/postgres/prreviewer.ListByPR/rows", err)
	}
	return reviewers, nil
}

func (s *PRReviewerStorage) CountByPR(ctx context.Context, prID uuid.UUID) (int, error) {
	var cnt int
	if err := s.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM pr_reviewers WHERE pr_id = $1
    `, prID).Scan(&cnt); err != nil {
		return 0, e.Wrap("storage/postgres/prreviewer.CountByPR", err)
	}
	return cnt, nil
}

func (s *PRReviewerStorage) Add(ctx context.Context, prID, reviewerID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
        INSERT INTO pr_reviewers (pr_id, reviewer_id)
        VALUES ($1, $2)
    `, prID, reviewerID)
	return e.Wrap("storage/postgres/prreviewer.Add", err)
}

func (s *PRReviewerStorage) Remove(ctx context.Context, prID, reviewerID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
        DELETE FROM pr_reviewers WHERE pr_id = $1 AND reviewer_id = $2
    `, prID, reviewerID)
	if err != nil {
		return e.Wrap("storage/postgres/prreviewer.Remove", err)
	}
	if tag.RowsAffected() == 0 {
		return e.ErrNotFound
	}
	return nil
}

func (s *PRReviewerStorage) Reassign(ctx context.Context, prID, oldUserID uuid.UUID) (domain.PullRequest, uuid.UUID, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/begin", err)
	}
	defer tx.Rollback(ctx)

	var pr domain.PullRequest
	if err := tx.QueryRow(ctx, `
        SELECT pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at
        FROM pull_requests
        WHERE pull_request_id = $1
        FOR UPDATE
    `, prID).Scan(
		&pr.PullRequestId, &pr.PullRequestName, &pr.AuthorId, &pr.Status,
		&pr.AssignedReviewers, &pr.CreatedAt, &pr.MergedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PullRequest{}, uuid.Nil, e.ErrNotFound
		}
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/select_pr", err)
	}

	if pr.Status == "MERGED" {
		return domain.PullRequest{}, uuid.Nil, e.ErrConflict
	}

	rows, err := tx.Query(ctx, `
        SELECT reviewer_id
        FROM pr_reviewers
        WHERE pr_id = $1
    `, prID)
	if err != nil {
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/select_reviewers", err)
	}
	defer rows.Close()

	var oldFound bool
	for rows.Next() {
		var rid uuid.UUID
		if err := rows.Scan(&rid); err != nil {
			return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/scan_reviewers", err)
		}
		if rid == oldUserID {
			oldFound = true
		}
	}
	if err := rows.Err(); err != nil {
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/reviewers_err", err)
	}
	if !oldFound {
		return domain.PullRequest{}, uuid.Nil, e.ErrConflict
	}

	var authorTeamName string
	if err := tx.QueryRow(ctx, `
        SELECT team_name
        FROM users
        WHERE user_id = $1
    `, pr.AuthorId).Scan(&authorTeamName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PullRequest{}, uuid.Nil, e.ErrNotFound
		}
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/select_author_team", err)
	}

	var newReviewerID uuid.UUID
	err = tx.QueryRow(ctx, `
        SELECT u.user_id
        FROM users u
        WHERE u.team_name = $1
          AND u.is_active = TRUE
          AND u.user_id <> $2
          AND NOT EXISTS (
              SELECT 1 FROM pr_reviewers prr
              WHERE prr.pr_id = $3 AND prr.reviewer_id = u.user_id
          )
        ORDER BY u.user_id
        LIMIT 1
    `, authorTeamName, pr.AuthorId, prID).Scan(&newReviewerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.PullRequest{}, uuid.Nil, e.ErrConflict
		}
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/select_candidate", err)
	}

	tag, err := tx.Exec(ctx, `
        DELETE FROM pr_reviewers
        WHERE pr_id = $1 AND reviewer_id = $2
    `, prID, oldUserID)
	if err != nil {
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/delete_old", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.PullRequest{}, uuid.Nil, e.ErrConflict
	}

	if _, err := tx.Exec(ctx, `
        INSERT INTO pr_reviewers (pr_id, reviewer_id)
        VALUES ($1, $2)
    `, prID, newReviewerID); err != nil {
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/insert_new", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.PullRequest{}, uuid.Nil, e.Wrap("storage/postgres/prreviewer.Reassign/commit", err)
	}

	return pr, newReviewerID, nil
}
