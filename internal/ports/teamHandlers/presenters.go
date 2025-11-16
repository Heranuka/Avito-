package teamhandlers

import "github.com/gin-gonic/gin"

// тело запроса /team/add
type createTeamRequest struct {
	TeamName string          `json:"team_name" binding:"required"`
	Members  []teamMemberDTO `json:"members"  binding:"required"`
}

// DTO под OpenAPI TeamMember
type teamMemberDTO struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

// DTO под OpenAPI Team
type teamDTO struct {
	TeamName string          `json:"team_name"`
	Members  []teamMemberDTO `json:"members"`
}

// Обёртка ответа /team/add ({"team": {...}})
type teamResponse struct {
	Team teamDTO `json:"team"`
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
