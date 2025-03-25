package request

type ToothpasteRequest struct {
	ProductId   string `json:"productId"  validate:"required"`
	Brand       string `json:"brand" validate:"required"`
	Title       string `json:"title" validate:"required"`
	Price       string `json:"price" validate:"required"`
	Volume      string `json:"volume" validate:"required"`
	Quantity    string `json:"quantity" validate:"required"`
	Description string `json:"description"`
	Category    string `json:"category" validate:"required"`
	Color       string `json:"color"`
	Scent       string `json:"scent"`
	Flavor      string `json:"flavor"`
	Form        string `json:"form"`
	Benefits    string `json:"benefits"`
	Mfd         string `json:"mfd"`
	Exp         string `json:"exp" validate:"required"`
	Type        string `json:"type"`
	ModeOfUse   string `json:"modeOfUse"`
	Gender      string `json:"gender"`
	AgeRange    string `json:"ageRange"`
	Country     string `json:"country"`
	Rate        string `json:"rate"`
	Cqc         string `json:"cqc"`
	Photo       string `json:"photo"`
	Weight      string `json:"weight"`
	Dimensions  string `json:"dimensions"`
	Ingredients string `json:"ingredients"`
	Company     string `json:"company"`
	Discount    string `json:"discount"`
}
