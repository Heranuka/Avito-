package service

import "context"

type Service struct {
	PrService         PRService
	PrReviewerService PRReviewerService
	TeamService       TeamService
	UserService       UserService
}

//go:generate go run github.com/golang/mock/mockgen@latest -package=mocks -destination=./service_repos_mocks.go avito_task/internal/service TeamRepo,UserRepo,PRReviewerRepo,PRRepo

func NewService(
	pr PRService,
	prr PRReviewerService,
	team TeamService,
	user UserService) *Service {
	return &Service{
		PrService:         pr,
		PrReviewerService: prr,
		TeamService:       team,
		UserService:       user,
	}
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
