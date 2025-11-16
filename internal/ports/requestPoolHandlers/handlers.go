package requestpoolhandlers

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
type PRHandler interface {
	Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
	GetWithReviewers(ctx context.Context, prID uuid.UUID) (domain.PullRequest, error)
	GetPullRequestWithReviewers(ctx context.Context, prID uuid.UUID) (domain.PullRequest, error)
}
type PRReviewerLister interface {
	ListByPR(ctx context.Context, prID uuid.UUID) ([]string, error)
}

type Handler struct {
	logger    *slog.Logger
	prHandler PRHandler
}

func NewHandler(logger *slog.Logger, prHandler PRHandler) *Handler {
	return &Handler{
		logger:    logger,
		prHandler: prHandler,
	}
}

func (h *Handler) Create(c *gin.Context) {
	start := time.Now()
	h.logger.Info("PR Create: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)

	var req domain.PostPullRequestCreateJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("PR Create: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "PR_EXISTS", err.Error())
		return
	}

	prID, err := uuid.Parse(req.PullRequestId)
	if err != nil {
		h.logger.Warn("PR Create: invalid pull_request_id",
			slog.String("pull_request_id", req.PullRequestId),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "PR_EXISTS", "invalid pull_request_id")
		return
	}

	authorID, err := uuid.Parse(req.AuthorId)
	if err != nil {
		h.logger.Warn("PR Create: invalid author_id",
			slog.String("author_id", req.AuthorId),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "PR_EXISTS", "invalid author_id")
		return
	}

	in := domain.PullRequest{
		PullRequestId:     prID.String(),
		PullRequestName:   req.PullRequestName,
		AuthorId:          authorID.String(),
		AssignedReviewers: []string{},
	}

	out, err := h.prHandler.Create(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("PR Create: invalid",
				slog.Any("error", err),
				slog.String("pull_request_id", prID.String()),
				slog.String("author_id", authorID.String()),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusBadRequest, "PR_EXISTS", err.Error())
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("PR Create: not found",
				slog.Any("error", err),
				slog.String("author_id", authorID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("PR Create: conflict",
				slog.Any("error", err),
				slog.String("pull_request_id", prID.String()),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusConflict, "PR_EXISTS", "PR id already exists")
		default:
			h.logger.Error("PR Create: internal error",
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusInternalServerError, "PR_EXISTS", "internal error")
		}
		return
	}

	resp := out

	h.logger.Info("PR Create: success",
		slog.String("pr_id", out.PullRequestId),
		slog.Int("status", http.StatusCreated),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusCreated, resp)
}

// ---------- /pullRequest/merge ----------

func (h *Handler) Merge(c *gin.Context) {
	start := time.Now()
	h.logger.Info("PR Merge: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
	)

	var req domain.PostPullRequestMergeJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("PR Merge: bad request",
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "PR_MERGED", err.Error())
		return
	}

	id, err := uuid.Parse(req.PullRequestId)
	if err != nil {
		h.logger.Warn("PR Merge: invalid pull_request_id",
			slog.String("pull_request_id", req.PullRequestId),
			slog.Any("error", err),
			slog.Int("status", http.StatusBadRequest),
			slog.Duration("latency", time.Since(start)),
		)
		writeError(c, http.StatusBadRequest, "PR_MERGED", "invalid pull_request_id")
		return
	}

	out, err := h.prHandler.Merge(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("PR Merge: invalid",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusBadRequest, "PR_MERGED", err.Error())
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("PR Merge: not found",
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("PR Merge: conflict",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusConflict, "PR_MERGED", err.Error())
		default:
			h.logger.Error("PR Merge: internal error",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			writeError(c, http.StatusInternalServerError, "PR_MERGED", "internal error")
		}
		return
	}

	resp := out

	h.logger.Info("PR Merge: success",
		slog.String("pr_id", out.PullRequestId),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetWithReviewers(c *gin.Context) {
	prIDStr := c.Query("pull_request_id")
	if prIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pull_request_id required"})
		return
	}
	prID, err := uuid.Parse(prIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pull_request_id"})
		return
	}

	pr, err := h.prHandler.GetPullRequestWithReviewers(c, prID)
	if err != nil {
		if errors.Is(err, e.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	c.JSON(http.StatusOK, pr)
}
