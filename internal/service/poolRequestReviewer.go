package service

import (
	"avito_task/internal/domain"
	"context"
	"errors"

	"github.com/google/uuid"
)

type PRReviewerRepo interface {
	ListByPR(ctx context.Context, prID uuid.UUID) ([]*domain.PRReviewer, error)
	CountByPR(ctx context.Context, prID uuid.UUID) (int, error)
	Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
	Remove(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
}

var (
	ErrMerged           = errors.New("pr already merged")
	ErrMaxReviewers     = errors.New("max 2 reviewers")
	ErrInactiveReviewer = errors.New("reviewer inactive")
	ErrSameAsAuthor     = errors.New("reviewer is author")
	ErrWrongTeam        = errors.New("reviewer not allowed by team rule")
)

type PRReviewerService struct {
	prReviewerRepo PRReviewerRepo
	prRepo         PRRepo
	userRepo       UserRepo
	tx             TxManager
}

func NewPRReviewerService(prReviewerRepo PRReviewerRepo, prRepo PRRepo, userRepo UserRepo, tx TxManager) *PRReviewerService {
	return &PRReviewerService{
		prReviewerRepo: prReviewerRepo,
		prRepo:         prRepo,
		userRepo:       userRepo,
		tx:             tx,
	}
}
func (s *PRReviewerService) ListByPR(ctx context.Context, prID uuid.UUID) ([]*domain.PRReviewer, error) {
	return s.prReviewerRepo.ListByPR(ctx, prID)
}

func (s *PRReviewerService) CountByPR(ctx context.Context, prID uuid.UUID) (int, error) {
	return s.prReviewerRepo.CountByPR(ctx, prID)
}

func (s *PRReviewerService) Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error {
	pr, err := s.prRepo.Get(ctx, prID)
	if err != nil {
		return err
	}
	if pr.Status == "MERGED" {
		return ErrMerged
	}

	cnt, err := s.prReviewerRepo.CountByPR(ctx, prID)
	if err != nil {
		return err
	}
	if cnt >= 2 {
		return ErrMaxReviewers
	}

	reviewer, err := s.userRepo.Get(ctx, reviewerID)
	if err != nil {
		return err
	}
	if !reviewer.IsActive {
		return ErrInactiveReviewer
	}

	author, err := s.userRepo.Get(ctx, pr.AuthorID)
	if err != nil {
		return err
	}
	if reviewer.ID == author.ID {
		return ErrSameAsAuthor
	}
	if reviewer.TeamID != author.TeamID {
		return ErrWrongTeam
	}

	if err := s.prReviewerRepo.Add(ctx, prID, reviewerID); err != nil {
		return err
	}

	cnt++
	if cnt >= 2 && pr.NeedMoreReviewers {
		pr.NeedMoreReviewers = false
		if _, err := s.prRepo.Update(ctx, pr); err != nil {
			return err
		}
	}
	return nil
}

func (s *PRReviewerService) Remove(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error {
	pr, err := s.prRepo.Get(ctx, prID)
	if err != nil {
		return err
	}
	if pr.Status == "MERGED" {
		return ErrMerged
	}

	if err := s.prReviewerRepo.Remove(ctx, prID, reviewerID); err != nil {
		return err
	}

	if !pr.NeedMoreReviewers {
		pr.NeedMoreReviewers = true
		if _, err := s.prRepo.Update(ctx, pr); err != nil {
			return err
		}
	}
	return nil
}
