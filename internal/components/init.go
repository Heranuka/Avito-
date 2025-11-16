package components

import (
	"avito_task/internal/config"
	"avito_task/internal/ports"
	"avito_task/internal/service"
	"avito_task/internal/storage/postgres"
	"avito_task/pkg/logger"
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
)

type Components struct {
	logger     *slog.Logger
	HttpServer *ports.Server
	Postgres   *postgres.Postgres
}

func InitComponents(ctx context.Context, wg *sync.WaitGroup, cfg *config.Config, baseLogger *slog.Logger) (*Components, error) {
	start := time.Now()
	log := baseLogger.With(
		slog.String("component", "bootstrap"),
		slog.String("env", cfg.Env),
	)
	log.Info("init: start",
		slog.String("http_port", cfg.Http.Port),
		slog.String("pg_host", cfg.Postgres.Host),
		slog.Int("pg_port", cfg.Postgres.Port),
	)

	storage, err := postgres.NewPostgres(ctx, cfg)
	if err != nil {
		log.Error("init: postgres failed",
			slog.String("stage", "postgres"),
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		return nil, fmt.Errorf("failed to init postgres: %w", err)
	}
	log.Info("init: postgres ok",
		slog.String("stage", "postgres"),
		slog.Duration("latency", time.Since(start)),
	)

	cwd, err := os.Getwd()
	if err != nil {
		log.Error("init: getwd failed",
			slog.Any("error", err),
		)
		return nil, err
	}
	log.Info("init: working directory",
		slog.String("cwd", cwd),
	)
	services := service.NewServices(
		storage.PRs,   // prRepo poolrequest.PRRepo
		storage.Asg,   // prReviewerLister poolrequestreviewer.PRReviewerLister
		storage.Asg,   // prReviewerModifier poolrequestreviewer.PRReviewerModifier
		storage.Asg,   // prReviewerReassigner poolrequestreviewer.PRReviewerReassigner
		storage.PRs,   // prReviewerRepo poolrequestreviewer.PRRepo
		storage.Users, // prReviewerUserRepo poolrequestreviewer.UserRepo
		storage.Users, // userRepoB userservice.PRRepository
		storage.Teams, // teamRepo teamservice.TeamRepo
		storage.Users, // userStatsRepo userservice.StatsRepository
		storage.Users, // userRepository userservice.UserRepository
		storage.Asg,   // poolrequestPRReviewerRepo poolrequest.PRReviewerRepo
		storage.Pool,  // pgPool *pgxpool.Pool
	)

	httpServer := ports.NewServer(log.With(slog.String("component", "http")), cfg, services.UserService, services.TeamService, services.PRService, services.PRReviewerService)
	log.Info("init: http server ok",
		slog.Duration("total_latency", time.Since(start)),
	)

	return &Components{
		logger:     log,
		HttpServer: httpServer,
		Postgres:   storage,
	}, nil
}

func (c *Components) ShutdownAll() {
	start := time.Now()
	c.logger.Info("shutdown: start")
	c.Postgres.Close()
	c.logger.Info("shutdown: postgres closed",
		slog.Duration("latency", time.Since(start)),
	)
}

func SetupLogger(env string) *slog.Logger {
	switch env {
	case "local":
		return logger.SetupPrettySlog()
	case "dev":
		return slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case "prod":
		return slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	default:
		return slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}
}
