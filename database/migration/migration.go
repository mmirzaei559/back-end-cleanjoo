package migration

import (
	"fmt"
	"log"
	"time"

	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
)

func RunMigration() {
	// Disable foreign key checks (for MySQL)
	database.DB.Exec("SET FOREIGN_KEY_CHECKS = 0")

	// Migration groups in proper order
	migrationGroups := [][]interface{}{
		// Group 1: Independent tables with no foreign keys
		{
			&entity.Color{},
			&entity.Size{},
			&entity.Gender{},
			&entity.Model{},
			&entity.BlogCategory{},
			&entity.BlogTag{},
		},

		// Group 2: Tables that only depend on Group 1
		{
			&entity.User{},
			&entity.Category{},
		},

		// Group 3: Tables that depend on User
		{
			&entity.Admin{},
			&entity.ShippingAddress{},
			&entity.Cart{},
		},

		// Group 4: Tables that depend on both User and other tables
		{
			&entity.Product{},
			&entity.Blog{},
		},

		// Group 5: Tables with more complex dependencies
		{
			&entity.ProductVariant{},
			&entity.Order{},
			&entity.Review{},
			&entity.BlogComment{},
			&entity.BlogImage{},
		},

		// Group 6: Tables that depend on multiple other tables
		{
			&entity.ProductVariantEditHistory{},
			&entity.OrderItem{},
			&entity.Payment{},
			&entity.Discount{},
			&entity.AdminLog{},
		},

		// Group 7: Image tables (may reference multiple entities)
		{
			&entity.Image{},
		},
	}

	// Run migrations for each group
	for _, group := range migrationGroups {
		if err := database.DB.AutoMigrate(group...); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
	}

	// Re-enable foreign key checks
	database.DB.Exec("SET FOREIGN_KEY_CHECKS = 1")

	// Create join tables
	joinTables := []struct {
		name  string
		model interface{}
	}{
		{"product_blog_relations", &struct {
			ProductID uint `gorm:"primaryKey"`
			BlogID    uint `gorm:"primaryKey"`
			CreatedAt time.Time
		}{}},
		{"blog_post_tags", &struct {
			BlogID uint `gorm:"primaryKey"`
			TagID  uint `gorm:"primaryKey"`
		}{}},
	}

	for _, table := range joinTables {
		if !database.DB.Migrator().HasTable(table.name) {
			err := database.DB.Table(table.name).AutoMigrate(table.model)
			if err != nil {
				log.Printf("Warning: Failed to create join table %s: %v", table.name, err)
			}
		}
	}

	// Add composite indexes
	indexes := []struct {
		table   string
		index   string
		columns string
	}{
		{"product_variants", "idx_product_attributes", "product_id, color_id, size_id, gender_id, model_id"},
		{"admin_logs", "idx_admin_action", "admin_id, created_at"},
	}

	for _, idx := range indexes {
		if !database.DB.Migrator().HasIndex(idx.table, idx.index) {
			err := database.DB.Exec(fmt.Sprintf("CREATE INDEX %s ON %s(%s)", idx.index, idx.table, idx.columns)).Error
			if err != nil {
				log.Printf("Warning: Failed to create index %s on %s: %v", idx.index, idx.table, err)
			}
		}
	}

	fmt.Println("Schema migrated successfully!")
}
