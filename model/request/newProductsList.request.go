package request

type NewProductsListRequest struct {
	Brand    string `json:"brand"  validate:"required"`
	Title    string `json:"title"  validate:"required"`
	Price    string `json:"price"  validate:"required"`
	Volume   string `json:"volume"  validate:"required"`
	Photo    string `json:"photo"  validate:"required"`
	Weight   string `json:"weight"  validate:"required"`
	Discount string `json:"discount"`
}
