package ports

import (
	"avito_task/internal/config"
	requestpoolhandlers "avito_task/internal/ports/requestPoolHandlers"
	requestpoolreview "avito_task/internal/ports/requestPoolReview"
	teamhandlers "avito_task/internal/ports/teamHandlers"
	userhandlers "avito_task/internal/ports/userHandlers"
	poolRequestServ "avito_task/internal/service/poolRequest"
	poolRequestReviewServ "avito_task/internal/service/poolRequestReviewer"
	teamServ "avito_task/internal/service/team"
	userServ "avito_task/internal/service/user"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	logger *slog.Logger
	server *gin.Engine
	cfg    config.Config
}

func NewServer(logger *slog.Logger, cfg *config.Config, userService *userServ.UserService, teamService *teamServ.TeamService, prService *poolRequestServ.PRService, prReviewService *poolRequestReviewServ.PRReviewerService) *Server {
	userHandler := userhandlers.NewHandler(logger, userService, userService, userService)
	teamHandler := teamhandlers.NewHandler(logger, teamService, userService)
	prHandler := requestpoolhandlers.NewHandler(logger, prService)
	prReviewHandler := requestpoolreview.NewHandler(logger, prReviewService, prReviewService, prReviewService)
	srv := InitRouter(logger, userHandler, teamHandler, prHandler, prReviewHandler)
	return &Server{
		logger: logger,
		server: srv,
		cfg:    *cfg,
	}
}

func InitRouter(logger *slog.Logger,
	userHandler *userhandlers.Handler,
	teamHandler *teamhandlers.Handler,
	rpHandler *requestpoolhandlers.Handler,
	prReviewHandler *requestpoolreview.Handler) *gin.Engine {

	r := gin.Default()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Static and swagger omitted...

	team := r.Group("/team")
	{
		team.POST("/add", teamHandler.CreateTeam)
		team.GET("/get", teamHandler.GetTeamByName) // expects ?team_name query param
	}

	users := r.Group("/users")
	{
		users.GET("/stats", userHandler.GetReviewAssignmentsStats)
		users.POST("/deactivateTeamUsersAndReassignPRs", userHandler.DeactivateTeamUsersAndReassignPRs)
		users.POST("/setIsActive", userHandler.SetIsActive)
		users.GET("/getReview", userHandler.GetUserReviews) // expects ?user_id query param
	}

	pr := r.Group("/pullRequest")
	{
		pr.POST("/create", rpHandler.Create)
		pr.POST("/merge", rpHandler.Merge)
		pr.POST("/reassign", prReviewHandler.ReassignReviewer) // body with pull_request_id and old_user_id
	}

	// Для requestpoolreview добавьте маршруты, если нужны, например:
	reviewers := r.Group("/reviewers")
	{
		reviewers.GET("/:id", prReviewHandler.ListReviewers) // GET /reviewers/{id} - path param id
		reviewers.GET("/:id/count", prReviewHandler.CountReviewers)
		reviewers.POST("/:id/add", prReviewHandler.AddReviewer)                    // POST /reviewers/{id}/add
		reviewers.POST("/:id/remove/:reviewer_id", prReviewHandler.RemoveReviewer) // POST /reviewers/{id}/remove/{reviewer_id}
	}

	return r
}

func (s *Server) Run(ctx context.Context) error {
	errChan := make(chan error, 1)

	srv := &http.Server{
		Addr:    ":" + s.cfg.Http.Port,
		Handler: s.server,
	}

	go func() {
		s.logger.Info("Starting listening", slog.String("port", s.cfg.Http.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("Server failed to start", slog.Any("err", err))
			errChan <- fmt.Errorf("ListenAndServe error: %w", err)
			return
		}
		errChan <- nil
	}()

	select {
	case <-ctx.Done():
		s.logger.Info("Shutting down the server...", slog.String("reason", ctx.Err().Error()))
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("Server forced to shutdown", slog.Any("err", err))
			return err
		}
		s.logger.Info("Server stopped gracefully")
		return nil

	case err := <-errChan:
		if err != nil {
			s.logger.Error("HttpServer failed", slog.Any("err", err))
			return err
		}
		s.logger.Info("HttpServer stopped gracefully (without external signal).")
		return nil
	}
}

/*
POST /teams, GET /teams, PATCH /teams/{id} — управление командами; уникальность имени и 409 при конфликте.
POST /users, GET /users, PATCH /users/{id} — управление пользователями и активностью; валидировать team_id.
POST /prs — создать PR: title, author_id; сервер назначает ревьюеров согласно правилам; need_more_reviewers=true при <2.
GET /prs/{id} — получить PR с ревьюерами; GET /prs?assignee=user_id — список PR, назначенных конкретному пользователю, включая неактивных (read-only).
POST /prs/{id}/reassign — тело: old_reviewer_id; сервер выбирает нового кандидата из команды old_reviewer; ошибка при MERGED.
PUT /prs/{id}/merge — идемпотентный; возвращает фактическое состояние.
Доп.: GET /stats — простая статистика (назначений по пользователям/PR). */
