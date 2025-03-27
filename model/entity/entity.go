package entity

import (
	"time"

	"github.com/mmirzaei559/back-end-cleanjoo/utils"
	"gorm.io/gorm"
)

type User struct {
	UserID    uint           `json:"user_id" gorm:"primaryKey;autoIncrement"`
	IsAdmin   bool           `json:"-" gorm:"default:false;index"`
	Email     string         `json:"email" gorm:"unique;not null;index"`
	Password  string         `json:"-" gorm:"column:password;select:false;not null"`
	FirstName string         `json:"first_name" gorm:"index"`
	LastName  string         `json:"last_name" gorm:"index"`
	Phone     string         `json:"phone" gorm:"index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type Admin struct {
	AdminID    uint           `json:"admin_id" gorm:"primaryKey;autoIncrement"`
	UserID     uint           `json:"user_id" gorm:"unique;not null;index"`
	User       User           `json:"-" gorm:"foreignKey:UserID"` // Link to existing user
	Privileges string         `json:"privileges" gorm:"type:enum('content','products','full');default:'content'"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

type AdminLog struct {
	LogID      uint      `json:"log_id" gorm:"primaryKey;autoIncrement"`
	AdminID    uint      `json:"admin_id" gorm:"index"`
	ActionType string    `json:"action_type" gorm:"type:enum('create','update','delete')"`
	Target     string    `json:"target"` // e.g., "product", "blog"
	TargetID   uint      `json:"target_id"`
	Details    string    `json:"details" gorm:"type:json"`
	Admin      Admin     `json:"-" gorm:"foreignKey:AdminID"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
}

// type AdminSession struct {
//     SessionID  string `gorm:"primaryKey;size:128"`
//     AdminID    uint   `gorm:"index"`
//     ExpiresAt  time.Time
//     IPAddress  string
//     CreatedAt  time.Time
// }

type Product struct {
	ID              uint             `json:"id" gorm:"primaryKey;autoIncrement"`
	Code            string           `json:"code" gorm:"unique;not null;index"` // Index on code
	Brand           string           `json:"brand" gorm:"not null"`
	EnName          string           `json:"en_name" gorm:"not null"`
	FrName          string           `json:"fr_name" gorm:"not null"`
	Description     string           `json:"description"`
	CountryOfOrigin string           `json:"country_of_origin"`
	CategoryID      uint             `json:"category_id" gorm:"index"`    // Index on category_id
	LastEditedBy    *uint            `json:"last_edited_by" gorm:"index"` // Track last editor
	Editor          *Admin           `json:"-" gorm:"foreignKey:LastEditedBy"`
	Category        Category         `json:"-" gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	RelatedBlogs    []Blog           `json:"-" gorm:"many2many:product_blog_relations;joinForeignKey:ProductID;joinReferences:BlogID"`
	Variants        []ProductVariant `json:"-" gorm:"foreignKey:ProductID"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	DeletedAt       gorm.DeletedAt   `json:"-" gorm:"index,column:deleted_at"`
}

type ProductVariant struct {
	ID            uint           `json:"product_variant_id" gorm:"primaryKey"`
	ProductID     uint           `json:"product_id" gorm:"not null"`
	ColorID       uint           `json:"color_id" gorm:"not null"`
	GenderID      uint           `json:"gender_id" gorm:"not null"`
	ModelID       uint           `json:"model_id" gorm:"not null"`
	SizeID        *uint          `json:"size_id" gorm:"index"` // Changed to pointer (nullable)
	Size          *Size          `json:"size,omitempty" gorm:"foreignKey:SizeID"`
	Stock         int            `json:"stock" gorm:"not null;default:0;check:stock >= 0"`
	Price         float64        `json:"price" gorm:"not null;index"`
	PackCount     int            `json:"pack_count"`
	Flavor        string         `json:"flavor"`
	NetContent    float64        `json:"net_content"`
	Form          string         `json:"form"`
	Benefits      string         `json:"benefits"`
	Scent         string         `json:"scent"`
	UnitOfVolume  string         `json:"unit_of_volume" gorm:"not null"`
	Mfd           string         `json:"mfd"`
	Exp           string         `json:"exp"`
	Weight        float64        `json:"weight"`
	Type          string         `json:"type"`
	IsAlternative bool           `json:"is_alternative"`
	IsRecommended bool           `json:"is_recommended" gorm:"index"`
	IsBestSeller  bool           `json:"is_best_seller" gorm:"index"`
	IsNew         bool           `json:"is_new" gorm:"index"`
	IsPopular     bool           `json:"is_popular" gorm:"index"`
	ModeOfUse     string         `json:"mode_of_use"`
	AgeRange      string         `json:"ageRange"`
	Cqc           string         `json:"cqc"`
	Dimensions    string         `json:"dimensions"`
	Ingredients   string         `json:"ingredients"`
	Composition   string         `json:"composition"`
	Product       Product        `json:"-" gorm:"foreignKey:ProductID"`
	Color         Color          `json:"-" gorm:"foreignKey:ColorID"`
	Gender        Gender         `json:"-" gorm:"foreignKey:GenderID"`
	Model         Model          `json:"-" gorm:"foreignKey:ModelID"`
	Images        []Image        `json:"-" gorm:"foreignKey:ProductVariantID"`
	Reviews       []Review       `json:"-" gorm:"foreignKey:ProductVariantID"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index,column:deleted_at"`
}

type ProductVariantEditHistory struct {
	HistoryID    uint           `json:"history_id" gorm:"primaryKey;autoIncrement"`
	VariantID    uint           `json:"variant_id" gorm:"index"`
	AdminID      uint           `json:"admin_id" gorm:"index"`
	ChangedField string         `json:"changed_field" gorm:"type:enum('price','stock','color','size','all')"`
	OldValue     string         `json:"old_value" gorm:"type:text"`
	NewValue     string         `json:"new_value" gorm:"type:text"`
	CreatedAt    time.Time      `json:"created_at" gorm:"index"`
	Variant      ProductVariant `json:"-" gorm:"foreignKey:VariantID"`
	Editor       Admin          `json:"-" gorm:"foreignKey:AdminID"`
	ActionType   string         `json:"action_type" gorm:"type:enum('create','update','delete')"`
}

type Image struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	ProductVariantID uint           `json:"product_variant_id" gorm:"not null"`
	SmallImageURL    string         `json:"small_image_url" gorm:"not null"`
	MediumImageURL   string         `json:"medium_image_url" gorm:"not null"`
	LargeImageURL    string         `json:"large_image_url" gorm:"not null"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type Color struct {
	ID   uint   `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"unique;not null"`
}

type Size struct {
	ID   uint   `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"unique;not null"`
}

type Gender struct {
	ID   uint   `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"unique;not null"`
}

type Model struct {
	ID   uint   `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"unique;not null"`
}

type Category struct {
	CategoryID       uint           `json:"category_id" gorm:"primaryKey;autoIncrement"`
	Name             string         `json:"name" gorm:"not null;index"`
	ParentCategoryID *uint          `json:"parent_category_id"`
	ParentCategory   *Category      `json:"-" gorm:"foreignKey:ParentCategoryID"` // Self-referencing foreign key
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type Order struct {
	OrderID     uint           `json:"order_id" gorm:"primaryKey;autoIncrement"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	TotalAmount float64        `json:"total_amount" gorm:"not null"`
	Status      string         `json:"status" gorm:"type:enum('pending', 'processing', 'shipped', 'delivered', 'cancelled');default:'pending';index"`
	User        User           `json:"-" gorm:"foreignKey:UserID"` // Foreign key relationship
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index,column:deleted_at"`
}

type OrderItem struct {
	OrderItemID      uint           `json:"order_item_id" gorm:"primaryKey;autoIncrement"`
	ProductVariantID uint           `json:"product_variant_id" gorm:"not null;index"`
	OrderID          uint           `json:"order_id" gorm:"not null;index"`
	Quantity         int            `json:"quantity" gorm:"not null"`
	Price            float64        `json:"price" gorm:"not null"`
	ProductVariant   ProductVariant `json:"-" gorm:"foreignKey:ProductVariantID"`
	Order            Order          `json:"-" gorm:"foreignKey:OrderID"` // Foreign key relationship
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type Payment struct {
	PaymentID     uint           `json:"payment_id" gorm:"primaryKey;autoIncrement"`
	OrderID       uint           `json:"order_id" gorm:"not null;unique;index"`
	PaymentMethod string         `json:"payment_method" gorm:"type:enum('credit_card', 'paypal', 'bank_transfer');not null;index"`
	Amount        float64        `json:"amount" gorm:"not null"`
	Status        string         `json:"status" gorm:"type:enum('pending', 'completed', 'failed');default:'pending';index"`
	TransactionID string         `json:"transaction_id" gorm:"index"`
	Order         Order          `json:"-" gorm:"foreignKey:OrderID"` // Foreign key relationship
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index,column:deleted_at"`
}

type ShippingAddress struct {
	AddressID   uint           `json:"address_id" gorm:"primaryKey;autoIncrement"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	AddressLine string         `json:"address_line" gorm:"not null"`
	City        string         `json:"city" gorm:"not null;index"`
	State       string         `json:"state" gorm:"not null;index"`
	PostalCode  string         `json:"postal_code" gorm:"not null;index"`
	Country     string         `json:"country" gorm:"not null;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index,column:deleted_at"`
}

type Review struct {
	ReviewID         uint           `json:"review_id" gorm:"primaryKey;autoIncrement"`
	ProductVariantID uint           `json:"product_variant_id" gorm:"not null;index"`
	UserID           uint           `json:"user_id" gorm:"not null;index"`
	Rating           int            `json:"rating" gorm:"check:rating BETWEEN 1 AND 5"`
	Comment          string         `json:"comment"`
	ProductVariant   ProductVariant `json:"-" gorm:"foreignKey:ProductVariantID"`
	User             User           `json:"-" gorm:"foreignKey:UserID"` // Foreign key relationship
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index,column:deleted_at"`
}

type Cart struct {
	CartID           uint           `json:"cart_id" gorm:"primaryKey;autoIncrement"`
	ProductVariantID uint           `json:"product_variant_id" gorm:"not null;index"`
	UserID           uint           `json:"user_id" gorm:"not null;index"`
	ProductVariant   ProductVariant `json:"-" gorm:"foreignKey:ProductVariantID"`
	User             User           `json:"-" gorm:"foreignKey:UserID"` // Foreign key relationship
	Quantity         int            `json:"quantity" gorm:"not null"`
	AddedAt          time.Time      `json:"added_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index,column:deleted_at"`
}

type Discount struct {
	DiscountID       uint            `json:"discount_id" gorm:"primaryKey;autoIncrement"`
	Code             string          `json:"code" gorm:"unique;not null;size:50;index"`
	Value            float64         `json:"value" gorm:"not null;check:value >= 0"` // Prevent negative values
	ProductID        *uint           `json:"product_id" gorm:"index"`
	ProductVariantID *uint           `json:"product_variant_id" gorm:"index"`
	ValidFrom        time.Time       `json:"valid_from" gorm:"index"`
	ValidTo          time.Time       `json:"valid_to" gorm:"index"`
	MaxUses          int             `json:"max_uses"`
	Uses             int             `json:"uses" gorm:"default:0"`
	CreatedBy        uint            `json:"created_by" gorm:"index"`
	Creator          Admin           `json:"-" gorm:"foreignKey:CreatedBy"`
	Product          *Product        `json:"-" gorm:"foreignKey:ProductID"`
	ProductVariant   *ProductVariant `json:"-" gorm:"foreignKey:ProductVariantID"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	DeletedAt        gorm.DeletedAt  `json:"-" gorm:"index"`
}

type Blog struct {
	BlogID      uint           `json:"blog_id" gorm:"primaryKey;autoIncrement"`
	Title       string         `json:"title" gorm:"not null;index"`
	Slug        string         `json:"slug" gorm:"unique;not null;size:100;index"` // Added size limit
	Content     string         `json:"content" gorm:"type:longtext;not null"`      // Changed to longtext
	Excerpt     string         `json:"excerpt"`
	Featured    bool           `json:"featured" gorm:"default:false"`
	Status      string         `json:"status" gorm:"type:enum('draft','published','archived');default:'draft';index"`
	AuthorID    uint           `json:"author_id" gorm:"not null;index"`
	CategoryID  uint           `json:"category_id" gorm:"index"`
	PublishedAt *time.Time     `json:"published_at,omitempty" gorm:"index"` // Added index
	Author      Admin          `json:"-" gorm:"foreignKey:AuthorID"`        // Changed from User
	Category    BlogCategory   `json:"-" gorm:"foreignKey:CategoryID"`
	Tags        []BlogTag      `json:"-" gorm:"many2many:blog_post_tags;joinForeignKey:BlogID;joinReferences:TagID"`
	Comments    []BlogComment  `json:"-" gorm:"foreignKey:BlogID"`
	Images      []BlogImage    `json:"-" gorm:"foreignKey:BlogID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type BlogCategory struct {
	CategoryID  uint           `json:"category_id" gorm:"primaryKey;autoIncrement"`
	Name        string         `json:"name" gorm:"unique;not null"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type BlogTag struct {
	TagID     uint           `json:"tag_id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name" gorm:"unique;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type BlogImage struct {
	ImageID    uint           `json:"image_id" gorm:"primaryKey;autoIncrement"`
	BlogID     uint           `json:"blog_id" gorm:"not null;index"`
	URL        string         `json:"url" gorm:"not null"`
	AltText    string         `json:"alt_text"`
	IsFeatured bool           `json:"is_featured" gorm:"default:false"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

type BlogComment struct {
	CommentID uint           `json:"comment_id" gorm:"primaryKey;autoIncrement"`
	BlogID    uint           `json:"blog_id" gorm:"not null;index"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	ParentID  *uint          `json:"parent_id,omitempty" gorm:"index"`
	Content   string         `json:"content" gorm:"type:text;not null;size:1000"`
	Approved  bool           `json:"approved" gorm:"default:false;index"`
	User      User           `json:"-" gorm:"foreignKey:UserID"`
	Replies   []BlogComment  `json:"-" gorm:"foreignKey:ParentID"`
	CreatedAt time.Time      `json:"created_at" gorm:"index"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type PasswordResetToken struct {
	ID        uint      `gorm:"primaryKey"`
	Token     string    `gorm:"uniqueIndex;size:64;not null"`
	UserID    uint      `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"not null"`
}

// BeforeCreate generates a secure token before creation
func (t *PasswordResetToken) BeforeCreate(tx *gorm.DB) error {
	token, err := utils.GenerateRandomString(32)
	if err != nil {
		return err
	}
	t.Token = token
	t.ExpiresAt = time.Now().Add(1 * time.Hour) // 1 hour expiration
	return nil
}

// Relationship models (for many-to-many relationships)
type ProductBlogRelation struct {
	ProductID uint `gorm:"primaryKey"`
	BlogID    uint `gorm:"primaryKey"`
	CreatedAt time.Time
}

type BlogPostTag struct {
	BlogID uint `gorm:"primaryKey"`
	TagID  uint `gorm:"primaryKey"`
}
