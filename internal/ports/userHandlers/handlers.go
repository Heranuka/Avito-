package userhandlers

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type UserService interface {
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListActiveByTeam(ctx context.Context, teamID string) ([]domain.User, error)
	SetIsActive(ctx context.Context, id uuid.UUID, active bool) (domain.User, error)
	DeactivateTeamUsersAndReassignPRs(ctx context.Context, teamName string) error
}

type PRService interface {
	ListReviewPRs(ctx context.Context, userID uuid.UUID) ([]domain.PullRequestShort, error)
}

type StatsService interface {
	GetReviewAssignmentsCountByUser(ctx context.Context) ([]domain.ReviewAssignmentStats, error)
}
type Handler struct {
	logger       *slog.Logger
	userHandler  UserService
	prpHandler   PRService
	statsHandler StatsService
}

func NewHandler(logger *slog.Logger, userHandler UserService,
	prpHandler PRService,
	statsHandler StatsService) *Handler {
	return &Handler{
		logger:       logger,
		userHandler:  userHandler,
		prpHandler:   prpHandler,
		statsHandler: statsHandler,
	}
}

// ---------- /users/setIsActive ----------

func (h *Handler) SetIsActive(c *gin.Context) {
	start := time.Now()
	h.logger.Info("SetIsActive: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)
	var req domain.PostUsersSetIsActiveJSONBody
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("SetIsActive: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "NOT_FOUND", err.Error())
		return
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		h.logger.Warn("SetIsActive: invalid UUID",
			slog.String("user_id", req.UserId),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "INVALID_UUID", "invalid user_id format")
		return
	}

	u, err := h.userHandler.SetIsActive(c.Request.Context(), userID, req.IsActive)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("SetIsActive: not found",
				slog.String("user_id", req.UserId),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusNotFound, "NOT_FOUND", "user not found")
		default:
			h.logger.Error("SetIsActive: internal error",
				slog.String("user_id", req.UserId),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusInternalServerError, "NOT_FOUND", "internal error")
		}
		return
	}

	resp := domain.User{
		UserId:   u.UserId,
		Username: u.Username,
		TeamName: u.TeamName,
		IsActive: u.IsActive,
	}

	h.logger.Info("SetIsActive: success",
		slog.String("user_id", u.UserId),
		slog.Bool("is_active", u.IsActive),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, resp)
}

// ---------- /users/getReview?user_id=... ----------

func (h *Handler) GetUserReviews(c *gin.Context) {
	start := time.Now()
	userIDParam := c.Query("user_id")

	h.logger.Info("GetUserReviews: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("user_id_query", userIDParam),
	)

	if userIDParam == "" {
		h.logger.Warn("GetUserReviews: missing user_id",
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "NOT_FOUND", "user_id is required")
		return
	}

	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		h.logger.Warn("GetUserReviews: invalid UUID",
			slog.String("user_id", userIDParam),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "INVALID_UUID", "invalid user_id format")
		return
	}

	prs, err := h.prpHandler.ListReviewPRs(c.Request.Context(), userID)
	if err != nil && !errors.Is(err, e.ErrNotFound) {
		h.logger.Error("GetUserReviews: internal error",
			slog.String("user_id", userIDParam),
			slog.Any("error", err),
			slog.Int("status", http.StatusInternalServerError),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusInternalServerError, "NOT_FOUND", "internal error")
		return
	}

	out := make([]domain.PullRequestShort, len(prs))
	copy(out, prs)

	resp := struct {
		UserID       string      `json:"user_id"`
		PullRequests interface{} `json:"pull_requests"`
	}{
		UserID:       userIDParam,
		PullRequests: out,
	}

	h.logger.Info("GetUserReviews: success",
		slog.String("user_id", userIDParam),
		slog.Int("prs_count", len(out)),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetReviewAssignmentsStats(c *gin.Context) {
	ctx := c.Request.Context()

	stats, err := h.statsHandler.GetReviewAssignmentsCountByUser(ctx)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "failed to get stats")
		return
	}

	c.JSON(http.StatusOK, stats)
}
func (h *Handler) DeactivateTeamUsersAndReassignPRs(c *gin.Context) {
	teamName := c.Query("team_name")
	if teamName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "team_name query param required"})
		return
	}

	err := h.userHandler.DeactivateTeamUsersAndReassignPRs(c.Request.Context(), teamName)
	if err != nil {
		h.logger.Error("DeactivateTeamUsersAndReassignPRs failed",
			slog.String("team_name", teamName),
			slog.Any("error", err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	h.logger.Info("DeactivateTeamUsersAndReassignPRs success", slog.String("team_name", teamName))

	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow()
}
