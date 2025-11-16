package teamhandlers

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type TeamHandler interface {
	GetByName(ctx context.Context, name string) (domain.Team, error)
	Create(ctx context.Context, t domain.Team) (domain.Team, error)
}

type UserHandler interface {
	ListActiveByTeam(ctx context.Context, teamID string) ([]domain.User, error)
}

type Handler struct {
	logger      *slog.Logger
	teamHandler TeamHandler
	userHandler UserHandler
}

func NewHandler(logger *slog.Logger, teamHandler TeamHandler, userHandler UserHandler) *Handler {
	return &Handler{
		logger:      logger,
		teamHandler: teamHandler,
		userHandler: userHandler,
	}
}

// ---------- /team/get?team_name=... ----------

func (h *Handler) GetTeamByName(c *gin.Context) {
	start := time.Now()
	teamName := c.Query("team_name")

	h.logger.Info("GetTeamByName: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("team_name_query", teamName),
	)

	if strings.TrimSpace(teamName) == "" {
		h.logger.Warn("GetTeamByName: missing team_name",
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "NOT_FOUND", "team_name is required")
		return
	}

	team, err := h.teamHandler.GetByName(c.Request.Context(), teamName)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("GetTeamByName: not found",
				slog.String("team_name", teamName),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusNotFound, "NOT_FOUND", "team not found")
		default:
			h.logger.Error("GetTeamByName: internal error",
				slog.String("team_name", teamName),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusInternalServerError, "NOT_FOUND", "internal error")
		}
		return
	}

	users, err := h.userHandler.ListActiveByTeam(c.Request.Context(), team.TeamName)
	if err != nil && !errors.Is(err, e.ErrNotFound) {
		h.logger.Error("GetTeamByName: list members failed",
			slog.String("team_id", team.TeamName),
			slog.Any("error", err),
			slog.Int("status", http.StatusInternalServerError),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusInternalServerError, "NOT_FOUND", "internal error")
		return
	}

	members := make([]domain.TeamMember, 0, len(users))
	for _, u := range users {
		members = append(members, domain.TeamMember{
			UserId:   u.UserId,
			Username: u.Username,
			IsActive: u.IsActive,
		})
	}

	resp := domain.Team{
		TeamName: team.TeamName,
		Members:  team.Members,
	}

	h.logger.Info("GetTeamByName: success",
		slog.String("team_id", team.TeamName),
		slog.String("team_name", team.TeamName),
		slog.Int("members", len(members)),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, resp)
}

// ---------- /team/add ----------

func (h *Handler) CreateTeam(c *gin.Context) {
	start := time.Now()
	h.logger.Info("CreateTeam: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)

	var req struct {
		TeamName string `json:"team_name"`
		Members  []struct {
			UserID   string `json:"user_id"`
			Username string `json:"username"`
			IsActive bool   `json:"is_active"`
		} `json:"members"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("CreateTeam: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "TEAM_EXISTS", err.Error())
		return
	}

	name := strings.TrimSpace(req.TeamName)
	if name == "" {
		h.logger.Warn("CreateTeam: empty team_name",
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "TEAM_EXISTS", "team_name is required")
		return
	}

	membersDomain := make([]domain.TeamMember, len(req.Members))
	for i, m := range req.Members {
		membersDomain[i] = domain.TeamMember{
			UserId:   m.UserID,
			Username: m.Username,
			IsActive: m.IsActive,
		}
	}

	teamDomain := domain.Team{
		TeamName: name,
		Members:  membersDomain,
	}

	team, err := h.teamHandler.Create(c.Request.Context(), teamDomain)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("CreateTeam: invalid",
				slog.String("team_name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusBadRequest, "TEAM_EXISTS", err.Error())
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("CreateTeam: conflict",
				slog.String("team_name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusBadRequest, "TEAM_EXISTS", "team_name already exists")
		default:
			h.logger.Error("CreateTeam: internal error",
				slog.String("team_name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusInternalServerError, "TEAM_EXISTS", "internal error")
		}
		return
	}

	resp := domain.Team{
		TeamName: team.TeamName,
		Members:  team.Members,
	}

	h.logger.Info("CreateTeam: success",
		slog.String("team_id", team.TeamName),
		slog.String("team_name", team.TeamName),
		slog.Int("members", len(team.Members)),
		slog.Int("status", http.StatusCreated),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusCreated, resp)
}
