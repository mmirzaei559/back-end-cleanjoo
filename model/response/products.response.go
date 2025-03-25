package response

type ProductResponse struct {
	Code            string  `json:"code" gorm:"not null;unique"`
	Brand           string  `json:"brand" gorm:"not null"`
	EnName          string  `json:"en_name" gorm:"not null"`
	FrName          string  `json:"fr_name" gorm:"not null"`
	Price           float64 `json:"price" gorm:"not null"`
	UnitOfVolume    string  `json:"unit_of_volume" gorm:"not null"`
	Quantity        int     `json:"quantity" gorm:"not null"`
	NetContent      float64 `json:"net_content"`
	Weight          float64 `json:"weight"`
	PackCount       int     `json:"pack_count"`
	Description     string  `json:"description"`
	Category        string  `json:"category" gorm:"not null"`
	SubCategory     string  `json:"sub_category"`
	Color           string  `json:"color"`
	Scent           string  `json:"scent"`
	Flavor          string  `json:"flavor"`
	Form            string  `json:"form"`
	Benefits        string  `json:"benefits"`
	Mfd             string  `json:"mfd"`
	Exp             string  `json:"exp"`
	Type            string  `json:"type"`
	ModeOfUse       string  `json:"mode_of_use"`
	Gender          string  `json:"gender"`
	AgeRange        string  `json:"ageRange"`
	CountryOfOrigin string  `json:"country_of_origin"`
	Rate            float64 `json:"rate"`
	Cqc             string  `json:"cqc"`
	Dimensions      string  `json:"dimensions"`
	Ingredients     string  `json:"ingredients"`
	Composition     string  `json:"composition"`
	Company         string  `json:"company"`
	DiscountPercent int     `json:"discount_percent"`
	IsAlternative   bool    `json:"is_alternative"`
	IsRecommended   bool    `json:"is_recommended"`
	IsPopular       bool    `json:"is_popular"`
	IsBestSeller    bool    `json:"is_best_seller"`
	IsNew           bool    `json:"is_new"`
	IsOffer         bool    `json:"is_offer"`
	Photos          string  `json:"photos"`
	Pic             string  `json:"pic" gorm:"not null"`
}
