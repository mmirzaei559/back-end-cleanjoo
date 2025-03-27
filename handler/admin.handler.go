package handler

import (
	"errors"

	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
	"gorm.io/gorm"

	"github.com/gofiber/fiber/v2"
)

type AdminHandler struct {
	DB *gorm.DB
}

// AdminLogin handles admin authentication
func (h *AdminHandler) AdminLogin(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	var admin entity.Admin
	if err := h.DB.Preload("User").
		Joins("JOIN users ON admins.user_id = users.user_id").
		Where("users.email = ?", req.Email).
		First(&admin).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.RespondWithError(c, fiber.StatusUnauthorized, "Invalid credentials")
		}
		utils.LogError(err, "AdminLogin find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not authenticate")
	}

	if !utils.CheckPasswordHash(req.Password, admin.User.Password) {
		return utils.RespondWithError(c, fiber.StatusUnauthorized, "Invalid credentials")
	}

	token, err := utils.GenerateAdminJWT(admin.AdminID, admin.Privileges)
	if err != nil {
		utils.LogError(err, "AdminLogin JWT")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not generate token")
	}

	// Don't return password hash
	admin.User.Password = ""

	return c.JSON(fiber.Map{
		"token": token,
		"admin": admin,
	})
}

// CreateAdminUser creates a new admin user
func (h *AdminHandler) CreateAdminUser(c *fiber.Ctx) error {
	type CreateAdminRequest struct {
		Email      string `json:"email" validate:"required,email"`
		Password   string `json:"password" validate:"required,min=8"`
		FirstName  string `json:"first_name" validate:"required"`
		LastName   string `json:"last_name" validate:"required"`
		Privileges string `json:"privileges" validate:"required,oneof=content products full"`
	}

	var req CreateAdminRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.LogError(err, "CreateAdminUser hash")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not process password")
	}

	// Start transaction
	tx := h.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create user
	user := entity.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsAdmin:   true,
	}

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return utils.RespondWithError(c, fiber.StatusConflict, "Email already registered")
		}
		utils.LogError(err, "CreateAdminUser create user")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not create user")
	}

	// Create admin record
	admin := entity.Admin{
		UserID:     user.UserID,
		Privileges: req.Privileges,
	}

	if err := tx.Create(&admin).Error; err != nil {
		tx.Rollback()
		utils.LogError(err, "CreateAdminUser create admin")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not create admin record")
	}

	if err := tx.Commit().Error; err != nil {
		utils.LogError(err, "CreateAdminUser commit")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not complete operation")
	}

	// Don't return password hash
	user.Password = ""

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":  user,
		"admin": admin,
	})
}

// GetAllUsers returns all users with pagination
func (h *AdminHandler) GetAllUsers(c *fiber.Ctx) error {
	pagination := utils.GetPaginationParams(c)
	offset := (pagination.Page - 1) * pagination.Limit

	var users []entity.User
	var total int64

	// Get total count
	if err := h.DB.Model(&entity.User{}).Count(&total).Error; err != nil {
		utils.LogError(err, "GetAllUsers count")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch users")
	}

	// Get paginated data
	if err := h.DB.Offset(offset).
		Limit(pagination.Limit).
		Find(&users).Error; err != nil {
		utils.LogError(err, "GetAllUsers find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch users")
	}

	// Remove sensitive data
	for i := range users {
		users[i].Password = ""
	}

	return c.JSON(utils.CreatePaginatedResponse(c, users, total, pagination.Page, pagination.Limit))
}

// GetAllProducts returns all products with pagination
func (h *AdminHandler) GetAllProducts(c *fiber.Ctx) error {
	pagination := utils.GetPaginationParams(c)
	offset := (pagination.Page - 1) * pagination.Limit

	var products []entity.Product
	var total int64

	// Get total count
	if err := h.DB.Model(&entity.Product{}).Count(&total).Error; err != nil {
		utils.LogError(err, "GetAllProducts count")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch products")
	}

	// Get paginated data with relations
	if err := h.DB.Preload("Variants").
		Preload("Category").
		Offset(offset).
		Limit(pagination.Limit).
		Find(&products).Error; err != nil {
		utils.LogError(err, "GetAllProducts find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch products")
	}

	return c.JSON(utils.CreatePaginatedResponse(c, products, total, pagination.Page, pagination.Limit))
}
