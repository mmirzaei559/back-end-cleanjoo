package response

type BlogResponse struct {
	Title       string `json:"title"  validate:"required"`
	Description string `json:"description"  validate:"required"`
	Photo       string `json:"photo"  validate:"required"`
	Like        string `json:"like"`
	Dislike     string `json:"dislike"`
}
