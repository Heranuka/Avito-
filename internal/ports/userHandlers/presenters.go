package userhandlers

type createUserRequest struct {
	Name     string `json:"name" binding:"required"`
	TeamID   string `json:"team_id" binding:"required"`
	IsActive *bool  `json:"is_active,omitempty"`
}
