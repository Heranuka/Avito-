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
	"github.com/google/uuid"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type TeamHandler interface {
	Get(ctx context.Context, id uuid.UUID) (domain.Team, error)
	GetByName(ctx context.Context, name string) (domain.Team, error)
	Create(ctx context.Context, t domain.Team) (domain.Team, error)
}

type UserHandler interface {
	ListActiveByTeam(ctx context.Context, teamID uuid.UUID) ([]*domain.User, error)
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

func (h *Handler) GetTeam(c *gin.Context) {
	start := time.Now()
	h.logger.Info("GetTeam: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("id_param", c.Param("id")),
	)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("GetTeam: invalid team id",
			slog.String("id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team id"})
		return
	}

	out, err := h.teamHandler.Get(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("GetTeam: not found",
				slog.String("team_id", id.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			h.logger.Error("GetTeam: internal error",
				slog.String("team_id", id.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("GetTeam: success",
		slog.String("team_id", out.ID.String()),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, out)
}

func (h *Handler) GetTeamByName(c *gin.Context) {
	start := time.Now()
	h.logger.Info("GetTeamByName: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("name_query", c.Query("name")),
	)

	name := c.Query("name")
	if name == "" {
		h.logger.Warn("GetTeamByName: missing name",
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	out, err := h.teamHandler.GetByName(c.Request.Context(), name)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("GetTeamByName: not found",
				slog.String("name", name),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			h.logger.Error("GetTeamByName: internal error",
				slog.String("name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("GetTeamByName: success",
		slog.String("team_id", out.ID.String()),
		slog.String("name", out.Name),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, out)
}

func (h *Handler) ListActiveUsersByTeam(c *gin.Context) {
	start := time.Now()
	h.logger.Info("ListActiveUsersByTeam: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("id_param", c.Param("id")),
	)

	teamID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("ListActiveUsersByTeam: invalid team id",
			slog.String("id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team id"})
		return
	}

	users, err := h.userHandler.ListActiveByTeam(c.Request.Context(), teamID)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("ListActiveUsersByTeam: team/users not found",
				slog.String("team_id", teamID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("ListActiveUsersByTeam: invalid request",
				slog.String("team_id", teamID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			h.logger.Error("ListActiveUsersByTeam: internal error",
				slog.String("team_id", teamID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("ListActiveUsersByTeam: success",
		slog.String("team_id", teamID.String()),
		slog.Int("users_count", len(users)),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, users)
}

func (h *Handler) CreateTeam(c *gin.Context) {
	start := time.Now()
	h.logger.Info("CreateTeam: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)

	var req createTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("CreateTeam: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		h.logger.Warn("CreateTeam: empty name",
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	team, err := h.teamHandler.Create(c.Request.Context(), domain.Team{Name: name})
	if err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("CreateTeam: invalid",
				slog.String("name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("CreateTeam: conflict",
				slog.String("name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("CreateTeam: internal error",
				slog.String("name", name),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("CreateTeam: success",
		slog.String("team_id", team.ID.String()),
		slog.String("name", team.Name),
		slog.Int("status", http.StatusCreated),
		slog.Duration("latency", time.Since(start)),
	)
	c.Header("Location", "/teams/"+team.ID.String())
	c.JSON(http.StatusCreated, team)
} //
