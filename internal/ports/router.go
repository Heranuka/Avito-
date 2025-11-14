package ports

import (
	"avito_task/internal/config"
	requestpoolhandlers "avito_task/internal/ports/requestPoolHandlers"
	requestpoolreview "avito_task/internal/ports/requestPoolReview"
	teamhandlers "avito_task/internal/ports/teamHandlers"
	userhandlers "avito_task/internal/ports/userHandlers"
	"avito_task/internal/service"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	logger *slog.Logger
	server *gin.Engine
	cfg    config.Config
}

func NewServer(logger *slog.Logger, cfg *config.Config, userService *service.UserService, teamService *service.TeamService, prService *service.PRService, prReviewService *service.PRReviewerService) *Server {
	userHandler := userhandlers.NewHandler(logger, userService)
	teamHandler := teamhandlers.NewHandler(logger, teamService, userService)
	prHandler := requestpoolhandlers.NewHandler(logger, prService)
	prReviewHandler := requestpoolreview.NewHandler(logger, prReviewService)
	srv := InitRouter(logger, userHandler, teamHandler, prHandler, prReviewHandler)
	return &Server{
		logger: logger,
		server: srv,
		cfg:    *cfg,
	}
}

func distPath() string {
	// путь к файлу текущего пакета
	_, thisFile, _, _ := runtime.Caller(0)
	// если этот код в пакете main рядом с /pr-dashboard/dist относительно проекта — скорректируй
	// например, репозиторий:
	//   backend/
	//   pr-dashboard/dist/
	// и файл находится в backend/internal/http/router.go
	// тогда:
	return filepath.Join(filepath.Dir(thisFile), "../../pr-dashboard/dist")
}

/*
func InitRouter(
	logger *slog.Logger,
	userHandler *userhandlers.Handler,
	teamHandler *teamhandlers.Handler,
	rpHandler *requestpoolhandlers.Handler,
	prReviewHandler *requestpoolreview.Handler,
) *gin.Engine {
	r := gin.Default()

	// middleware до маршрутов
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// CORS не обязателен, т.к. UI и API на 8080; при желании оставь:
	// cfg := cors.DefaultConfig()
	// cfg.AllowOrigins = []string{"http://localhost:8080"}
	// cfg.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}
	// cfg.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	// cfg.AllowCredentials = true
	// r.Use(cors.New(cfg))

	// пути к Vite build
	var distDir = "/app/dist"
	r.Static("/assets", filepath.Join(distDir, "assets"))
	r.GET("/", func(c *gin.Context) { c.File(filepath.Join(distDir, "index.html")) })
	r.NoRoute(func(c *gin.Context) { c.File(filepath.Join(distDir, "index.html")) })
	docsURL := ginSwagger.URL("http://localhost:8080/swagger/doc.json")
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, docsURL))

	// API группы
	pr := r.Group("/prs")
	{
		pr.POST("/", rpHandler.Create)
		pr.GET("/:id", rpHandler.Get)
		pr.PUT("/:id", rpHandler.Update)
		pr.POST("/:id/merge", rpHandler.Merge)

		pr.GET("/:id/reviewers", prReviewHandler.ListReviewers)
		pr.GET("/:id/reviewers/count", prReviewHandler.CountReviewers)
		pr.POST("/:id/reviewers", prReviewHandler.AddReviewer)
		pr.DELETE("/:id/reviewers/:reviewer_id", prReviewHandler.RemoveReviewer)
	}

	team := r.Group("/teams")
	{
		team.POST("/", teamHandler.CreateTeam)
		team.GET("/:id", teamHandler.GetTeam)
		team.GET("/by-name", teamHandler.GetTeamByName)
		team.GET("/:id/users/active", teamHandler.ListActiveUsersByTeam)
	}

	user := r.Group("/users")
	{
		user.POST("/", userHandler.CreateUser)
		user.GET("/:id", userHandler.GetUser)
	}

	return r
}
*/

func InitRouter(
	logger *slog.Logger,
	userHandler *userhandlers.Handler,
	teamHandler *teamhandlers.Handler,
	rpHandler *requestpoolhandlers.Handler,
	prReviewHandler *requestpoolreview.Handler,
) *gin.Engine {
	r := gin.Default()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	distDir := "/app/dist"
	r.Static("/assets", filepath.Join(distDir, "assets"))
	r.GET("/", func(c *gin.Context) { c.File(filepath.Join(distDir, "index.html")) })
	r.NoRoute(func(c *gin.Context) { c.File(filepath.Join(distDir, "index.html")) })

	docsURL := ginSwagger.URL("http://localhost:8080/swagger/doc.json")
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, docsURL))

	team := r.Group("/team")
	{
		// POST /team/add
		team.POST("/add", teamHandler.CreateTeam)
		// GET /team/get?team_name=...
		team.GET("/get", teamHandler.GetTeamByName)
	}

	users := r.Group("/users")
	{
		// POST /users/setIsActive
		users.POST("/setIsActive", userHandler.SetIsActive)
		// GET /users/getReview?user_id=...
		users.GET("/getReview", userHandler.GetUserReviews)
	}

	pr := r.Group("/pullRequest")
	{
		// POST /pullRequest/create
		pr.POST("/create", rpHandler.Create)
		// POST /pullRequest/merge
		pr.POST("/merge", rpHandler.Merge)
		// POST /pullRequest/reassign
		pr.POST("/reassign", prReviewHandler.ReassignReviewer)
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
