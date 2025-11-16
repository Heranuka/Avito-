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

type UserStorage struct {
	pool *pgxpool.Pool
}

func NewUserStorage(pool *pgxpool.Pool) *UserStorage {
	return &UserStorage{
		pool: pool,
	}
}

func (s *UserStorage) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	const query = `
        SELECT user_id, username, is_active, team_name
        FROM users
        WHERE user_id = $1
    `
	var user domain.User
	err := s.pool.QueryRow(ctx, query, id).Scan(&user.UserId, &user.Username, &user.IsActive, &user.TeamName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, e.ErrNotFound
		}
		return domain.User{}, e.Wrap("storage/postgres/user.Get", err)
	}
	return user, nil
}

func (s *UserStorage) ListActiveByTeam(ctx context.Context, teamName string) ([]domain.User, error) {
	rows, err := s.pool.Query(ctx, `
        SELECT user_id, username, is_active, team_name
        FROM users
        WHERE team_name = $1 AND is_active = TRUE
        ORDER BY username ASC
    `, teamName)
	if err != nil {
		return nil, e.Wrap("storage/postgres/user.ListActiveByTeam/query", err)
	}
	defer rows.Close()

	var out []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.UserId, &user.Username, &user.IsActive, &user.TeamName); err != nil {
			return nil, e.Wrap("storage/postgres/user.ListActiveByTeam/scan", err)
		}
		out = append(out, user)
	}
	if err := rows.Err(); err != nil {
		return nil, e.Wrap("storage/postgres/user.ListActiveByTeam/rows", err)
	}
	return out, nil
}

func (s *UserStorage) SetIsActive(ctx context.Context, userID uuid.UUID, active bool) (domain.User, error) {
	const query = `
        UPDATE users
        SET is_active = $2
        WHERE user_id = $1
        RETURNING user_id, username, is_active, team_name
    `

	var u domain.User
	err := s.pool.QueryRow(ctx, query, userID, active).
		Scan(&u.UserId, &u.Username, &u.IsActive, &u.TeamName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, e.ErrNotFound
		}
		return domain.User{}, e.Wrap("storage/postgres/user.SetIsActive", err)
	}
	return u, nil
}

func (s *UserStorage) ListReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error) {
	const query = `
        SELECT p.pull_request_id,
               p.pull_request_name,
               p.author_id,
               p.status
        FROM pull_requests p
        JOIN pr_reviewers r ON r.pr_id = p.pull_request_id
        WHERE r.reviewer_id = $1
        ORDER BY p.pull_request_name DESC
    `

	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, e.Wrap("storage/postgres/user.ListReviewPRs/query", err)
	}
	defer rows.Close()

	var out []domain.PullRequestShort
	for rows.Next() {
		var pr domain.PullRequestShort
		if err := rows.Scan(&pr.PullRequestId, &pr.PullRequestName, &pr.AuthorId, &pr.Status); err != nil {
			return nil, e.Wrap("storage/postgres/user.ListReviewPRs/scan", err)
		}
		out = append(out, pr)
	}
	if err := rows.Err(); err != nil {
		return nil, e.Wrap("storage/postgres/user.ListReviewPRs/rows_err", err)
	}

	return out, nil
}

func (s *UserStorage) GetReviewAssignmentsCountByUser(ctx context.Context) ([]domain.ReviewAssignmentStats, error) {
	const query = `
        SELECT reviewer_id, COUNT(*) as assign_count
        FROM pr_reviewers
        GROUP BY reviewer_id
        ORDER BY assign_count DESC
    `
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, e.Wrap("storage/postgres/user.GetReviewAssignmentsCountByUser/query", err)
	}
	defer rows.Close()

	var stats []domain.ReviewAssignmentStats
	for rows.Next() {
		var stat domain.ReviewAssignmentStats
		if err := rows.Scan(&stat.UserID, &stat.AssignCount); err != nil {
			return nil, e.Wrap("storage/postgres/user.GetReviewAssignmentsCountByUser/scan", err)
		}
		stats = append(stats, stat)
	}
	if rows.Err() != nil {
		return nil, e.Wrap("storage/postgres/user.GetReviewAssignmentsCountByUser/rows", rows.Err())
	}
	return stats, nil
}

func (s *UserStorage) DeactivateTeamUsersAndReassignPRs(ctx context.Context, teamName string) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Массовая деактивация
	_, err = tx.Exec(ctx, `
        UPDATE users
        SET is_active = false
        WHERE team_name = $1 AND is_active = true
    `, teamName)
	if err != nil {
		return err
	}

	// 2. Выбрать PR с деактивированными ревьюверами и заменить их на других
	rows, err := tx.Query(ctx, `
        SELECT pr_id, reviewer_id
        FROM pr_reviewers
        WHERE pr_id IN (
            SELECT pull_request_id FROM pull_requests WHERE status = 'OPEN'
        )
        AND reviewer_id IN (
            SELECT user_id FROM users WHERE team_name = $1 AND is_active = false
        )
    `, teamName)
	if err != nil {
		return err
	}
	defer rows.Close()

	type prReviewer struct {
		prID       string
		reviewerID string
	}
	var prs []prReviewer
	for rows.Next() {
		var prID, reviewerID string
		if err := rows.Scan(&prID, &reviewerID); err != nil {
			return err
		}
		prs = append(prs, prReviewer{prID, reviewerID})
	}

	for _, pr := range prs {
		newReviewerID, err := s.findActiveReviewerReplacement(ctx, pr.prID, pr.reviewerID, teamName, tx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
            UPDATE pr_reviewers SET reviewer_id = $1 WHERE pr_id = $2 AND reviewer_id = $3
        `, newReviewerID, pr.prID, pr.reviewerID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *UserStorage) findActiveReviewerReplacement(ctx context.Context, prID, oldReviewerID, teamName string, tx pgx.Tx) (string, error) {
	const query = `
        SELECT u.user_id
        FROM users u
        WHERE u.team_name = $1
          AND u.is_active = true
          AND u.user_id != $2
          AND u.user_id NOT IN (
              SELECT reviewer_id
              FROM pr_reviewers
              WHERE pr_id = $3
          )
        LIMIT 1
    `
	var newReviewerID string
	err := tx.QueryRow(ctx, query, teamName, oldReviewerID, prID).Scan(&newReviewerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", e.ErrNotFound
		}
		return "", e.Wrap("storage/postgres/findActiveReviewerReplacement", err)
	}
	return newReviewerID, nil
}
