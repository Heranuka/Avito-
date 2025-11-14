package service

import (
	"avito_task/internal/domain"
	"context"

	"github.com/google/uuid"
)

type UserRepo interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListActiveByTeam(ctx context.Context, teamID uuid.UUID) ([]*domain.User, error)
}

type UserService struct{ userRepo UserRepo }

func NewUserService(userRepo UserRepo) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}
func (s *UserService) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return s.userRepo.Get(ctx, id)
}

func (s *UserService) ListActiveByTeam(ctx context.Context, teamID uuid.UUID) ([]*domain.User, error) {
	list, err := s.userRepo.ListActiveByTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.User, 0, len(list))
	for i := range list {
		u := list[i]
		out = append(out, u)
	}
	return out, nil
}

func (s *UserService) Create(ctx context.Context, u domain.User) (domain.User, error) {
	return s.userRepo.Create(ctx, u)
}
