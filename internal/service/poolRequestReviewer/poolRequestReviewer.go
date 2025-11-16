package poolrequestreviewer

import (
	"avito_task/internal/domain"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

//go:generate mockgen -source=poolRequestReviewer.go -destination=mocks/mock.go
type PRReviewerLister interface {
	ListByPR(ctx context.Context, prID uuid.UUID) ([]string, error)
	CountByPR(ctx context.Context, prID uuid.UUID) (int, error)
}

type PRReviewerModifier interface {
	Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
	Remove(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
}

type PRReviewerReassigner interface {
	Reassign(ctx context.Context, prID uuid.UUID, oldUserID uuid.UUID) (domain.PullRequest, uuid.UUID, error)
}

type PRRepo interface {
	Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
	Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
}

type UserRepo interface {
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListActiveByTeam(ctx context.Context, teamName string) ([]domain.User, error)
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

var (
	ErrMerged           = errors.New("pr already merged")
	ErrMaxReviewers     = errors.New("max 2 reviewers")
	ErrInactiveReviewer = errors.New("reviewer inactive")
	ErrSameAsAuthor     = errors.New("reviewer is author")
	ErrWrongTeam        = errors.New("reviewer not allowed by team rule")
)

type PRReviewerService struct {
	prReviewerLister   PRReviewerLister
	prReviewerModifier PRReviewerModifier

	prReviewerReassigner PRReviewerReassigner
	prRepo               PRRepo
	userRepo             UserRepo
	tx                   TxManager
}

func NewPRReviewerService(
	prReviewerLister PRReviewerLister,
	prReviewerModifier PRReviewerModifier,
	prReviewerReassigner PRReviewerReassigner,
	prRepo PRRepo,
	userRepo UserRepo,
	tx TxManager) *PRReviewerService {
	return &PRReviewerService{
		prReviewerLister:     prReviewerLister,
		prReviewerModifier:   prReviewerModifier,
		prReviewerReassigner: prReviewerReassigner,
		prRepo:               prRepo,
		userRepo:             userRepo,
		tx:                   tx,
	}
}

func (s *PRReviewerService) ListByPR(ctx context.Context, prID uuid.UUID) ([]string, error) {
	return s.prReviewerLister.ListByPR(ctx, prID)
}

func (s *PRReviewerService) CountByPR(ctx context.Context, prID uuid.UUID) (int, error) {
	return s.prReviewerLister.CountByPR(ctx, prID)
}

func (s *PRReviewerService) Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error {
	pr, err := s.prRepo.Get(ctx, prID)
	if err != nil {
		return err
	}
	if pr.Status == "MERGED" {
		return ErrMerged
	}

	cnt, err := s.CountByPR(ctx, prID)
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

	authorID, err := uuid.Parse(pr.AuthorId)
	if err != nil {
		return fmt.Errorf("invalid UUID: %w", err)
	}
	author, err := s.userRepo.Get(ctx, authorID)

	if reviewer.UserId == author.UserId {
		return ErrSameAsAuthor
	}
	if reviewer.TeamName != author.TeamName {
		return ErrWrongTeam
	}

	if err := s.prReviewerModifier.Add(ctx, prID, reviewerID); err != nil {
		return err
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

	if err := s.prReviewerModifier.Remove(ctx, prID, reviewerID); err != nil {
		return err
	}
	return nil
}

func (s *PRReviewerService) Reassign(ctx context.Context, prID uuid.UUID, oldUserID uuid.UUID) (domain.PullRequest, uuid.UUID, error) {
	return s.prReviewerReassigner.Reassign(ctx, prID, oldUserID)
}
