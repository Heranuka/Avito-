package teamservice

import (
	"avito_task/internal/domain"
	"context"
)

//go:generate mockgen -source=team.go -destination=mocks/mock.go
type TeamRepo interface {
	GetByName(ctx context.Context, name string) (domain.Team, error)
	Create(ctx context.Context, t domain.Team) (domain.Team, error)
}

type TeamService struct {
	teamRepo TeamRepo
}

func NewTeamService(teamRepo TeamRepo) *TeamService {
	return &TeamService{
		teamRepo: teamRepo,
	}
}

func (s *TeamService) GetByName(ctx context.Context, name string) (domain.Team, error) {
	return s.teamRepo.GetByName(ctx, name)
}

func (s *TeamService) Create(ctx context.Context, t domain.Team) (domain.Team, error) {
	return s.teamRepo.Create(ctx, t)
}
