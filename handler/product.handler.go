package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
	"gorm.io/gorm"
)

type ProductHandler struct {
	DB *gorm.DB
}

func (h *ProductHandler) GetProductsByPriceRange(c *fiber.Ctx) error {
	// Using ParseFloat64 for price range
	minPrice, err := utils.ParseFloat64(c.Query("min_price", "0"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid minimum price format",
		})
	}

	maxPrice, err := utils.ParseFloat64(c.Query("max_price", "10000"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid maximum price format",
		})
	}

	var products []entity.Product
	if err := h.DB.Where("price BETWEEN ? AND ?", minPrice, maxPrice).Find(&products).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch products",
		})
	}

	return c.JSON(products)
}

func (h *ProductHandler) GetFeaturedProducts(c *fiber.Ctx) error {
	// Using ParseBool for featured flag
	isFeatured := utils.ParseBoolDefault(c.Query("featured", "true"), true)

	var products []entity.Product
	query := h.DB.Model(&entity.Product{})

	if isFeatured {
		query = query.Where("is_featured = ?", true)
	}

	if err := query.Find(&products).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not fetch products",
		})
	}

	return c.JSON(products)
}
