package requestpoolreview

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
type PRReviewerHandler interface {
	ListByPR(ctx context.Context, prID uuid.UUID) ([]*domain.PRReviewer, error)
	CountByPR(ctx context.Context, prID uuid.UUID) (int, error)
	Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
	Remove(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
}

type Handler struct {
	logger            *slog.Logger
	prReviewerHandler PRReviewerHandler
}

func NewHandler(logger *slog.Logger, prReviewerHandler PRReviewerHandler) *Handler {
	return &Handler{
		logger:            logger,
		prReviewerHandler: prReviewerHandler,
	}
}

func (h *Handler) ListReviewers(c *gin.Context) {
	start := time.Now()
	h.logger.Info("ListReviewers: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("pr_id_param", c.Param("id")),
	)

	prID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("ListReviewers: invalid pr id",
			slog.String("pr_id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
		return
	}

	items, err := h.prReviewerHandler.ListByPR(c.Request.Context(), prID)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("ListReviewers: not found",
				slog.String("pr_id", prID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			h.logger.Error("ListReviewers: internal error",
				slog.String("pr_id", prID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("ListReviewers: success",
		slog.String("pr_id", prID.String()),
		slog.Int("items", len(items)),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CountReviewers(c *gin.Context) {
	start := time.Now()
	h.logger.Info("CountReviewers: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("pr_id_param", c.Param("id")),
	)

	prID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("CountReviewers: invalid pr id",
			slog.String("pr_id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
		return
	}

	cnt, err := h.prReviewerHandler.CountByPR(c.Request.Context(), prID)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("CountReviewers: not found",
				slog.String("pr_id", prID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			h.logger.Error("CountReviewers: internal error",
				slog.String("pr_id", prID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("CountReviewers: success",
		slog.String("pr_id", prID.String()),
		slog.Int("count", cnt),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, gin.H{"count": cnt})
}

func (h *Handler) AddReviewer(c *gin.Context) {
	start := time.Now()
	h.logger.Info("AddReviewer: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("pr_id_param", c.Param("id")),
	)

	prID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("AddReviewer: invalid pr id",
			slog.String("pr_id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
		return
	}

	var req addReviewerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("AddReviewer: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reviewerID, err := uuid.Parse(req.ReviewerID)
	if err != nil {
		h.logger.Warn("AddReviewer: invalid reviewer_id",
			slog.String("reviewer_id", req.ReviewerID),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reviewer_id"})
		return
	}

	if err := h.prReviewerHandler.Add(c.Request.Context(), prID, reviewerID); err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("AddReviewer: invalid",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("AddReviewer: not found",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("AddReviewer: conflict",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("AddReviewer: internal error",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("AddReviewer: success",
		slog.String("pr_id", prID.String()),
		slog.String("reviewer_id", reviewerID.String()),
		slog.Int("status", http.StatusNoContent),
		slog.Duration("latency", time.Since(start)),
	)
	c.Status(http.StatusNoContent)
}

func (h *Handler) RemoveReviewer(c *gin.Context) {
	start := time.Now()
	h.logger.Info("RemoveReviewer: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("pr_id_param", c.Param("id")),
		slog.String("reviewer_id_param", c.Param("reviewer_id")),
	)

	prID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("RemoveReviewer: invalid pr id",
			slog.String("pr_id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
		return
	}

	reviewerID, err := uuid.Parse(c.Param("reviewer_id"))
	if err != nil {
		h.logger.Warn("RemoveReviewer: invalid reviewer id",
			slog.String("reviewer_id_param", c.Param("reviewer_id")),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reviewer id"})
		return
	}

	if err := h.prReviewerHandler.Remove(c.Request.Context(), prID, reviewerID); err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("RemoveReviewer: invalid",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("RemoveReviewer: not found",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("RemoveReviewer: conflict",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("RemoveReviewer: internal error",
				slog.String("pr_id", prID.String()),
				slog.String("reviewer_id", reviewerID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("RemoveReviewer: success",
		slog.String("pr_id", prID.String()),
		slog.String("reviewer_id", reviewerID.String()),
		slog.Int("status", http.StatusNoContent),
		slog.Duration("latency", time.Since(start)),
	)
	c.Status(http.StatusNoContent)
}
