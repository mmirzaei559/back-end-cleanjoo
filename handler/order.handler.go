package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"gorm.io/gorm"
)

type OrderInput struct {
	Products []struct {
		ProductID uint `json:"product_id"`
		Quantity  uint `json:"quantity"`
	} `json:"products"`
}

func CreateOrder(ctx *fiber.Ctx) error {

	var input OrderInput
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid input data",
		})
	}
	// Get the authenticated user's ID from the context
	userID, ok := ctx.Locals("userID").(string)
	// log.Println("userID___ ", userID)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "convert error",
		})
	}
	var user entity.User

	if err := database.DB.First(&user, userID).Error; err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "user not found",
		})
	}

	var order entity.Order
	order.UserID = uint(id)

	var totalPrice float64

	for _, item := range input.Products {

		var product entity.Product

		if err := database.DB.First(&product, item.ProductID).Error; err != nil {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Product not found",
			})
		}

		if product.Quantity < int(item.Quantity) {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Insufficient product quantity",
			})
		}

		product.Quantity -= int(item.Quantity)
		database.DB.Save(&product)

		order.Products = append(order.Products, product)
		totalPrice += product.Price * float64(item.Quantity)
	}

	order.TotalPrice = totalPrice
	database.DB.Create(&order)
	// Load the associated User data using Preload before returning the order
	database.DB.Preload("User").First(&order, order.ID)
	return ctx.JSON(order)
}

func GetAllOrders(ctx *fiber.Ctx) error {

	// Parse query parameters for filtering and sorting
	var filterParams struct {
		UserID    *uint `query:"user_id"`    // Filter by user ID
		ProductID *uint `query:"product_id"` // Filter by product ID
	}

	if err := ctx.QueryParser(&filterParams); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid query parameters"})
	}

	var sortParams struct {
		SortBy  string `query:"sort_by"`  // Field to sort by (e.g., "created_at", "total_price")
		OrderBy string `query:"order_by"` // "asc" or "desc" (default: "desc")
	}
	if err := ctx.QueryParser(&sortParams); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid query parameters"})
	}

	// Build the database query
	var orders []entity.Order
	query := database.DB.Preload("Products").Preload("User") // Load related data

	if filterParams.UserID != nil {
		query = query.Where("user_id = ?", *filterParams.UserID)
	}
	if filterParams.ProductID != nil {
		query = query.Joins("JOIN order_products ON order_products.order_id = orders.id").
			Where("order_products.product_id = ?", *filterParams.ProductID)
	}

	// Apply sorting (use a default if none is provided)
	if sortParams.SortBy == "" {
		sortParams.SortBy = "created_at"
	}
	if sortParams.OrderBy == "" {
		sortParams.OrderBy = "desc"
	}
	query = query.Order(gorm.Expr(sortParams.SortBy + " " + sortParams.OrderBy))

	query.Find(&orders) // Execute the query
	return ctx.JSON(orders)
}
