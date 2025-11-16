package requestpoolreview

import (
	"github.com/gin-gonic/gin"
)

type addReviewerRequest struct {
	ReviewerID string `json:"reviewer_id"`
}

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
