package userservice

import (
	"avito_task/internal/domain"
	"context"

	"github.com/google/uuid"
)

//go:generate mockgen -source=user.go -destination=mocks/mock.go
type UserRepository interface {
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListActiveByTeam(ctx context.Context, teamID string) ([]domain.User, error)
	SetIsActive(ctx context.Context, id uuid.UUID, active bool) (domain.User, error)
	DeactivateTeamUsersAndReassignPRs(ctx context.Context, teamName string) error
}

type PRRepository interface {
	ListReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error)
}

type StatsRepository interface {
	GetReviewAssignmentsCountByUser(ctx context.Context) ([]domain.ReviewAssignmentStats, error)
}

type UserService struct {
	userRepo        UserRepository
	prpRepository   PRRepository
	statsRepository StatsRepository
}

func NewUserService(userRepo UserRepository,
	prpRepository PRRepository,
	statsRepository StatsRepository) *UserService {
	return &UserService{
		userRepo:        userRepo,
		prpRepository:   prpRepository,
		statsRepository: statsRepository,
	}
}

func (s *UserService) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return s.userRepo.Get(ctx, id)
}

func (s *UserService) ListActiveByTeam(ctx context.Context, teamID string) ([]domain.User, error) {
	list, err := s.userRepo.ListActiveByTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(list))
	for i := range list {
		u := list[i]
		out = append(out, u)
	}
	return out, nil
}

func (s *UserService) SetIsActive(ctx context.Context, id uuid.UUID, active bool) (domain.User, error) {
	u, err := s.userRepo.Get(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	if u.IsActive == active {
		return u, nil
	}
	updated, err := s.userRepo.SetIsActive(ctx, id, active)
	if err != nil {
		return domain.User{}, err
	}
	return updated, nil
}

func (s *UserService) ListReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error) {
	prs, err := s.prpRepository.ListReviewPRs(ctx, userID)
	if err != nil {
		return nil, err
	}
	return prs, nil
}

func (s *UserService) GetReviewAssignmentsCountByUser(ctx context.Context) ([]domain.ReviewAssignmentStats, error) {
	return s.statsRepository.GetReviewAssignmentsCountByUser(ctx)
}

func (s *UserService) DeactivateTeamUsersAndReassignPRs(ctx context.Context, teamName string) error {
	return s.userRepo.DeactivateTeamUsersAndReassignPRs(ctx, teamName)
}
