package teamhandlers

type createTeamRequest struct {
	Name string `json:"name" binding:"required"`
}
