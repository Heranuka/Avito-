package service

import (
	"avito_task/internal/domain"
	"context"

	"github.com/google/uuid"
)

type TeamRepo interface {
	Get(ctx context.Context, id uuid.UUID) (domain.Team, error)
	GetByName(ctx context.Context, name string) (domain.Team, error)
	Create(ctx context.Context, t domain.Team) (domain.Team, error)
}

type TeamService struct{ teamRepo TeamRepo }

func NewTeamService(teamRepo TeamRepo) *TeamService {
	return &TeamService{
		teamRepo: teamRepo,
	}
}
func (s *TeamService) Get(ctx context.Context, id uuid.UUID) (domain.Team, error) {
	return s.teamRepo.Get(ctx, id)
}

func (s *TeamService) GetByName(ctx context.Context, name string) (domain.Team, error) {
	return s.teamRepo.GetByName(ctx, name)
}

func (s *TeamService) Create(ctx context.Context, t domain.Team) (domain.Team, error) {
	return s.teamRepo.Create(ctx, t)
}
