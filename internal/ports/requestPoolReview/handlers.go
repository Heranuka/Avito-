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
type PRReviewerLister interface {
	ListByPR(ctx context.Context, prID uuid.UUID) ([]string, error)
	CountByPR(ctx context.Context, prID uuid.UUID) (int, error)
}

type PRReviewerModifier interface {
	Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
	Remove(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
}

type PRReviewerReassigner interface {
	Reassign(ctx context.Context, prID uuid.UUID, oldUserID uuid.UUID) (domain.PullRequest, uuid.UUID, error)
}

type Handler struct {
	logger               *slog.Logger
	prReviewerLister     PRReviewerLister
	prReviewerModifier   PRReviewerModifier
	prReviewerReassigner PRReviewerReassigner
}

func NewHandler(logger *slog.Logger, prReviewerLister PRReviewerLister,
	prReviewerModifier PRReviewerModifier,
	prReviewerReassigner PRReviewerReassigner) *Handler {
	return &Handler{
		logger:               logger,
		prReviewerLister:     prReviewerLister,
		prReviewerModifier:   prReviewerModifier,
		prReviewerReassigner: prReviewerReassigner,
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

	items, err := h.prReviewerLister.ListByPR(c.Request.Context(), prID)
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

	cnt, err := h.prReviewerLister.CountByPR(c.Request.Context(), prID)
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

	var req struct {
		ReviewerID string `json:"reviewer_id"`
	}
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

	if err := h.prReviewerModifier.Add(c.Request.Context(), prID, reviewerID); err != nil {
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

	if err := h.prReviewerModifier.Remove(c.Request.Context(), prID, reviewerID); err != nil {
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

func (h *Handler) ReassignReviewer(c *gin.Context) {
	start := time.Now()
	h.logger.Info("ReassignReviewer: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)

	var req domain.PostPullRequestReassignJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("ReassignReviewer: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "NOT_ASSIGNED", err.Error())
		return
	}

	prID, err := uuid.Parse(req.PullRequestId)
	if err != nil {
		h.logger.Warn("ReassignReviewer: invalid pull_request_id",
			slog.String("pull_request_id", req.PullRequestId),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "NOT_ASSIGNED", "invalid pull_request_id")
		return
	}

	oldUserID, err := uuid.Parse(req.OldUserId)
	if err != nil {
		h.logger.Warn("ReassignReviewer: invalid old_user_id",
			slog.String("old_user_id", req.OldUserId),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "NOT_ASSIGNED", "invalid old_user_id")
		return
	}

	pr, replacedBy, err := h.prReviewerReassigner.Reassign(c.Request.Context(), prID, oldUserID)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("ReassignReviewer: not found",
				slog.String("pr_id", prID.String()),
				slog.String("old_user_id", oldUserID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("ReassignReviewer: conflict",
				slog.String("pr_id", prID.String()),
				slog.String("old_user_id", oldUserID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusConflict, "NO_CANDIDATE", err.Error())
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("ReassignReviewer: invalid",
				slog.String("pr_id", prID.String()),
				slog.String("old_user_id", oldUserID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusBadRequest, "NOT_ASSIGNED", err.Error())
		default:
			h.logger.Error("ReassignReviewer: internal error",
				slog.String("pr_id", prID.String()),
				slog.String("old_user_id", oldUserID.String()),
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusInternalServerError, "PR_MERGED", "internal error")
		}
		return
	}

	h.logger.Info("ReassignReviewer: success",
		slog.String("pr_id", prID.String()),
		slog.String("old_user_id", oldUserID.String()),
		slog.String("replaced_by", replacedBy.String()),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)

	resp := struct {
		PR         domain.PullRequest `json:"pr"`
		ReplacedBy string             `json:"replaced_by"`
	}{
		PR:         pr,
		ReplacedBy: replacedBy.String(),
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListByPR(c *gin.Context) {
	prIDStr := c.Query("pull_request_id")
	prID, err := uuid.Parse(prIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pull_request_id"})
		return
	}
	reviewers, err := h.prReviewerLister.ListByPR(c.Request.Context(), prID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, reviewers)
}
