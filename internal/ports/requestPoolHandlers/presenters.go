package requestpoolhandlers

import (
	"time"

	"github.com/gin-gonic/gin"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func writeError(c *gin.Context, status int, code, msg string) {
	c.JSON(status, errorResponse{
		Error: errorBody{
			Code:    code,
			Message: msg,
		},
	})
}

type createPRRequest struct {
	PullRequestID   string `json:"pull_request_id"   binding:"required"`
	PullRequestName string `json:"pull_request_name" binding:"required"`
	AuthorID        string `json:"author_id"         binding:"required"`
}

type mergePRRequest struct {
	PullRequestID string `json:"pull_request_id" binding:"required"`
}

type pullRequestDTO struct {
	PullRequestID     string     `json:"pull_request_id"`
	PullRequestName   string     `json:"pull_request_name"`
	AuthorID          string     `json:"author_id"`
	Status            string     `json:"status"`
	AssignedReviewers []string   `json:"assigned_reviewers"`
	CreatedAt         time.Time  `json:"createdAt"`
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
}

type createPRResponse struct {
	PR pullRequestDTO `json:"pr"`
}

type mergePRResponse struct {
	PR pullRequestDTO `json:"pr"`
}
