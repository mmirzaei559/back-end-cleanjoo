package request

type CategoryRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description" validate:"required"`
	Photo       string `json:"photo" validate:"required"`
}
