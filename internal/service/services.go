package service

import (
	poolrequest "avito_task/internal/service/poolRequest"
	poolrequestreviewer "avito_task/internal/service/poolRequestReviewer"
	teamservice "avito_task/internal/service/team"
	txmanager "avito_task/internal/service/txManager"
	userservice "avito_task/internal/service/user"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Services struct {
	PRService         *poolrequest.PRService
	PRReviewerService *poolrequestreviewer.PRReviewerService
	TeamService       *teamservice.TeamService
	UserService       *userservice.UserService
	TxManager         *txmanager.TxManager
}

func NewServices(
	prRepo poolrequest.PRRepo,
	prReviewerLister poolrequestreviewer.PRReviewerLister,
	prReviewerModifier poolrequestreviewer.PRReviewerModifier,
	prReviewerReassigner poolrequestreviewer.PRReviewerReassigner,
	prReviewerRepo poolrequestreviewer.PRRepo,
	prReviewerUserRepo poolrequestreviewer.UserRepo,
	userRepoB userservice.PRRepository,
	teamRepo teamservice.TeamRepo,
	userStatsRepo userservice.StatsRepository,
	userRepository userservice.UserRepository,
	poolrequestPRReviewerRepo poolrequest.PRReviewerRepo,
	pgPool *pgxpool.Pool,
) *Services {
	tx := txmanager.NewTxManager(pgPool)

	return &Services{
		PRService:         poolrequest.NewPRService(prRepo, poolrequestPRReviewerRepo, userRepository, prReviewerLister, tx),
		PRReviewerService: poolrequestreviewer.NewPRReviewerService(prReviewerLister, prReviewerModifier, prReviewerReassigner, prReviewerRepo, prReviewerUserRepo, tx),
		TeamService:       teamservice.NewTeamService(teamRepo),
		UserService:       userservice.NewUserService(userRepository, userRepoB, userStatsRepo),
		TxManager:         tx,
	}
}
