package requestpoolhandlers

type createPRRequest struct {
	Title    string `json:"title" binding:"required"`
	AuthorID string `json:"author_id" binding:"required"`
}

type updatePRRequest struct {
	Title             *string `json:"title,omitempty"`
	NeedMoreReviewers *bool   `json:"need_more_reviewers,omitempty"`
}
