package userhandlers

import (
	"avito_task/internal/domain"
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type UserHandler interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListActiveByTeam(ctx context.Context, teamID uuid.UUID) ([]*domain.User, error)
}

type Handler struct {
	logger      *slog.Logger
	userHandler UserHandler
}

func NewHandler(logger *slog.Logger, userHandler UserHandler) *Handler {
	return &Handler{
		logger:      logger,
		userHandler: userHandler,
	}
}

func (h *Handler) GetUser(c *gin.Context) {
	start := time.Now()
	h.logger.Info("GetUser: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("id_param", c.Param("id")),
	)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("GetUser: invalid user id",
			slog.String("id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	out, err := h.userHandler.Get(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("GetUser: internal error",
			slog.String("user_id", id.String()),
			slog.Any("error", err),
			slog.Int("status", http.StatusInternalServerError),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.logger.Info("GetUser: success",
		slog.String("user_id", out.ID.String()),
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
		slog.String("team_id_param", c.Param("id")),
	)

	teamID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("ListActiveUsersByTeam: invalid team id",
			slog.String("team_id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team id"})
		return
	}

	users, err := h.userHandler.ListActiveByTeam(c.Request.Context(), teamID)
	if err != nil {
		h.logger.Error("ListActiveUsersByTeam: internal error",
			slog.String("team_id", teamID.String()),
			slog.Any("error", err),
			slog.Int("status", http.StatusInternalServerError),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

func (h *Handler) CreateUser(c *gin.Context) {
	start := time.Now()
	h.logger.Info("CreateUser: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)

	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("CreateUser: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	teamID, err := uuid.Parse(req.TeamID)
	if err != nil {
		h.logger.Warn("CreateUser: invalid team_id",
			slog.String("team_id", req.TeamID),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}

	in := domain.User{
		Name:     req.Name,
		TeamID:   teamID,
		IsActive: active,
	}

	out, err := h.userHandler.Create(c.Request.Context(), in)
	if err != nil {
		h.logger.Warn("CreateUser: invalid or domain error",
			slog.String("name", req.Name),
			slog.String("team_id", teamID.String()),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.logger.Info("CreateUser: success",
		slog.String("user_id", out.ID.String()),
		slog.String("team_id", out.TeamID.String()),
		slog.Bool("is_active", out.IsActive),
		slog.Int("status", http.StatusCreated),
		slog.Duration("latency", time.Since(start)),
	)
	c.Header("Location", "/users/"+out.ID.String())
	c.JSON(http.StatusCreated, out)
}
