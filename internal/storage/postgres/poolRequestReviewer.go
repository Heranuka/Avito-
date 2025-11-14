package postgres

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PRReviewerStorage struct{ pool *pgxpool.Pool }

func (s *PRReviewerStorage) ListByPR(ctx context.Context, prID uuid.UUID) ([]*domain.PRReviewer, error) {
	rows, err := s.pool.Query(ctx, `
        SELECT id, reviewer_id, created_at
        FROM pr_reviewers
        WHERE pr_id = $1
        ORDER BY created_at ASC
    `, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.PRReviewer, 0, 2)
	for rows.Next() {
		var (
			id         uuid.UUID
			reviewerID uuid.UUID
			createdAt  time.Time
		)
		if err := rows.Scan(&id, &reviewerID, &createdAt); err != nil {
			return nil, err
		}
		out = append(out, &domain.PRReviewer{
			ID:         id,
			ReviewerID: reviewerID,
			CreatedAt:  createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PRReviewerStorage) CountByPR(ctx context.Context, prID uuid.UUID) (int, error) {
	var cnt int
	if err := s.pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM pr_reviewers WHERE pr_id = $1
    `, prID).Scan(&cnt); err != nil {
		return 0, err
	}
	return cnt, nil
}

func (s *PRReviewerStorage) Add(ctx context.Context, prID, reviewerID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
        INSERT INTO pr_reviewers (pr_id, reviewer_id)
        VALUES ($1, $2)
    `, prID, reviewerID)
	return mapPgErr(err)
}

func (s *PRReviewerStorage) Remove(ctx context.Context, prID, reviewerID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `
        DELETE FROM pr_reviewers WHERE pr_id = $1 AND reviewer_id = $2
    `, prID, reviewerID)
	if err != nil {
		return mapPgErr(err)
	}
	if ct.RowsAffected() == 0 {
		return e.ErrNotFound
	}
	return nil
}
