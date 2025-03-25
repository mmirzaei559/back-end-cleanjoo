package migration

import (
	"fmt"
	"log"
	"strings"

	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
)

func RunMigration() {
	err := database.DB.AutoMigrate(
		&entity.User{},
		&entity.Admin{},
		&entity.AdminLog{},
		&entity.Product{},
		&entity.ProductVariant{},
		&entity.ProductVariantEditHistory{},
		&entity.Image{},
		&entity.Color{},
		&entity.Size{},
		&entity.Gender{},
		&entity.Model{},
		&entity.Category{},
		&entity.Order{},
		&entity.OrderItem{},
		&entity.Payment{},
		&entity.ShippingAddress{},
		&entity.Review{},
		&entity.Cart{},
		&entity.Discount{},
		&entity.Blog{},
		&entity.BlogCategory{},
		&entity.BlogTag{},
		&entity.BlogImage{},
		&entity.BlogComment{},
	)

	if err != nil {
		log.Fatalf("Failed to autoMigrate schema: %v", err)
	}

	// Manually create join tables (GORM doesn't auto-create these)
	joinTables := []string{
		"product_blog_relations", // Product <> Blog many2many
		"blog_post_tags",         // Blog <> BlogTag many2many
	}

	for _, table := range joinTables {
		if !database.DB.Migrator().HasTable(table) {
			err := database.DB.Table(table).AutoMigrate(&struct{}{})
			if err != nil {
				log.Printf("Warning: Failed to create join table %s: %v", table, err)
			}
		}
	}

	// Add composite indexes that aren't auto-created
	indexes := map[string]string{
		"product_variants": "idx_product_attributes (product_id, color_id, size_id, gender_id, model_id)",
		"admin_logs":       "idx_admin_action (admin_id, created_at)",
	}

	for table, idx := range indexes {
		if !database.DB.Migrator().HasIndex(table, idx) {
			err := database.DB.Exec(fmt.Sprintf("CREATE INDEX %s ON %s(%s)", idx, table, strings.Split(idx, " ")[1])).Error
			if err != nil {
				log.Printf("Warning: Failed to create index on %s: %v", table, err)
			}
		}
	}

	fmt.Println("Schema migrated successfully!")
}
