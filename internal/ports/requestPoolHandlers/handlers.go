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
	Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
	Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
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

	var req createPRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("PR Create: bad request",
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	authorID, err := uuid.Parse(req.AuthorID)
	if err != nil {
		h.logger.Warn("PR Create: invalid author_id",
			slog.String("author_id", req.AuthorID),
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid author_id"})
		return
	}

	in := domain.PullRequest{
		Title:    req.Title,
		AuthorID: authorID,
	}

	out, err := h.prHandler.Create(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("PR Create: invalid",
				slog.Any("error", err),
				slog.String("title", req.Title),
				slog.String("author_id", authorID.String()),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("PR Create: not found",
				slog.Any("error", err),
				slog.String("author_id", authorID.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("PR Create: conflict",
				slog.Any("error", err),
				slog.String("author_id", authorID.String()),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("PR Create: internal error",
				slog.Any("error", err),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("PR Create: success",
		slog.String("pr_id", out.ID.String()),
		slog.Int("status", http.StatusCreated),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusCreated, out)
}

func (h *Handler) Get(c *gin.Context) {
	start := time.Now()
	h.logger.Info("PR Get: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("id_param", c.Param("id")),
	)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("PR Get: invalid id",
			slog.String("id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
		return
	}

	out, err := h.prHandler.Get(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, e.ErrNotFound) {
			h.logger.Warn("PR Get: not found",
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("PR Get: internal error",
			slog.String("pr_id", id.String()),
			slog.Any("error", err),
			slog.Int("status", http.StatusInternalServerError),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	h.logger.Info("PR Get: success",
		slog.String("pr_id", out.ID.String()),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, out)
}

func (h *Handler) Update(c *gin.Context) {
	start := time.Now()
	h.logger.Info("PR Update: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("id_param", c.Param("id")),
	)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("PR Update: invalid id",
			slog.String("id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
		return
	}

	var req updatePRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("PR Update: bad request",
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	in := domain.PullRequest{ID: id}
	if req.Title != nil {
		in.Title = *req.Title
	}
	if req.NeedMoreReviewers != nil {
		in.NeedMoreReviewers = *req.NeedMoreReviewers
	}

	out, err := h.prHandler.Update(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrInvalid):
			h.logger.Warn("PR Update: invalid",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusBadRequest),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("PR Update: not found",
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("PR Update: conflict",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("PR Update: internal error",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("PR Update: success",
		slog.String("pr_id", out.ID.String()),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, out)
}

func (h *Handler) Merge(c *gin.Context) {
	start := time.Now()
	h.logger.Info("PR Merge: request received",
		slog.String("method", c.Request.Method),
		slog.String("path", c.FullPath()),
		slog.String("id_param", c.Param("id")),
	)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.logger.Warn("PR Merge: invalid id",
			slog.String("id_param", c.Param("id")),
			slog.Any("error", err),
			slog.Duration("latency", time.Since(start)),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pr id"})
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
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrNotFound):
			h.logger.Warn("PR Merge: not found",
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusNotFound),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, e.ErrConflict):
			h.logger.Warn("PR Merge: conflict",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusConflict),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("PR Merge: internal error",
				slog.Any("error", err),
				slog.String("pr_id", id.String()),
				slog.Int("status", http.StatusInternalServerError),
				slog.Duration("latency", time.Since(start)),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}

	h.logger.Info("PR Merge: success",
		slog.String("pr_id", out.ID.String()),
		slog.Int("status", http.StatusOK),
		slog.Duration("latency", time.Since(start)),
	)
	c.JSON(http.StatusOK, out)
}
