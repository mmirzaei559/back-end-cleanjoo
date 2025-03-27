package handler

import (
	"errors"

	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
	"gorm.io/gorm"

	"github.com/gofiber/fiber/v2"
)

// UserHandler struct to hold DB connection
type UserHandler struct {
	DB *gorm.DB
}

// CreateUser creates a new regular user
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var user entity.User
	if err := c.BodyParser(&user); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		utils.LogError(err, "CreateUser password hash")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not process password")
	}

	user.Password = hashedPassword
	user.IsAdmin = false

	if err := h.DB.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return utils.RespondWithError(c, fiber.StatusConflict, "User already exists")
		}
		utils.LogError(err, "CreateUser database create")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not create user")
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetAllUsers returns paginated list of users
func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	pagination := utils.GetPaginationParams(c)
	offset := (pagination.Page - 1) * pagination.Limit

	var users []entity.User
	var total int64

	if err := h.DB.Model(&entity.User{}).Count(&total).Error; err != nil {
		utils.LogError(err, "GetAllUsers count")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch users")
	}

	if err := h.DB.Offset(offset).Limit(pagination.Limit).Find(&users).Error; err != nil {
		utils.LogError(err, "GetAllUsers find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch users")
	}

	return c.JSON(utils.CreatePaginatedResponse(c, users, total, pagination.Page, pagination.Limit))
}

// GetUser returns a single user by ID
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	userID, err := utils.ParseUint(c.Params("id"))
	if err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid user ID format")
	}

	var user entity.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.RespondWithError(c, fiber.StatusNotFound, "User not found")
		}
		utils.LogError(err, "GetUser find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch user")
	}

	return c.JSON(user)
}

// UpdateUser updates user details
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	userID, err := utils.ParseUint(c.Params("id"))
	if err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid user ID format")
	}

	var user entity.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.RespondWithError(c, fiber.StatusNotFound, "User not found")
		}
		utils.LogError(err, "UpdateUser find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch user")
	}

	var updateData entity.User
	if err := c.BodyParser(&updateData); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Protect sensitive fields
	updateData.Password = ""
	updateData.IsAdmin = user.IsAdmin

	if err := h.DB.Model(&user).Updates(updateData).Error; err != nil {
		utils.LogError(err, "UpdateUser update")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not update user")
	}

	return c.JSON(user)
}

// DeleteUser soft deletes a user
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	userID, err := utils.ParseUint(c.Params("id"))
	if err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid user ID format")
	}

	var user entity.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.RespondWithError(c, fiber.StatusNotFound, "User not found")
		}
		utils.LogError(err, "DeleteUser find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch user")
	}

	if err := h.DB.Delete(&user).Error; err != nil {
		utils.LogError(err, "DeleteUser delete")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not delete user")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// GetUserAddress gets a user's shipping address
func (h *UserHandler) GetUserAddress(c *fiber.Ctx) error {
	userID, err := utils.ParseUint(c.Params("id"))
	if err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid user ID format")
	}

	var address entity.ShippingAddress
	if err := h.DB.Where("user_id = ?", userID).First(&address).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.RespondWithError(c, fiber.StatusNotFound, "Address not found")
		}
		utils.LogError(err, "GetUserAddress find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch address")
	}

	return c.JSON(address)
}

// UpdateUserAddress updates or creates a shipping address
func (h *UserHandler) UpdateUserAddress(c *fiber.Ctx) error {
	userID, err := utils.ParseUint(c.Params("id"))
	if err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid user ID format")
	}

	var address entity.ShippingAddress
	if err := c.BodyParser(&address); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid address data")
	}

	// Validate ownership
	if address.UserID != 0 && address.UserID != userID {
		return utils.RespondWithError(c, fiber.StatusForbidden, "Address does not belong to user")
	}
	address.UserID = userID

	// Check for existing address
	var existing entity.ShippingAddress
	err = h.DB.Where("user_id = ?", userID).First(&existing).Error

	if err == nil {
		// Update existing
		if err := h.DB.Model(&existing).Updates(address).Error; err != nil {
			utils.LogError(err, "UpdateUserAddress update")
			return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not update address")
		}
		return c.JSON(existing)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		utils.LogError(err, "UpdateUserAddress find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Database error")
	}

	// Create new
	if err := h.DB.Create(&address).Error; err != nil {
		utils.LogError(err, "UpdateUserAddress create")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not create address")
	}

	return c.Status(fiber.StatusCreated).JSON(address)
}

// LoginUser handles user authentication
func (h *UserHandler) LoginUser(c *fiber.Ctx) error {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&credentials); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	var user entity.User
	if err := h.DB.Where("email = ?", credentials.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.RespondWithError(c, fiber.StatusUnauthorized, "Invalid credentials")
		}
		utils.LogError(err, "LoginUser find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not authenticate")
	}

	if !utils.CheckPasswordHash(credentials.Password, user.Password) {
		return utils.RespondWithError(c, fiber.StatusUnauthorized, "Invalid credentials")
	}

	token, err := utils.GenerateUserJWT(user.UserID)
	if err != nil {
		utils.LogError(err, "LoginUser JWT")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not generate token")
	}

	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    user.UserID,
			"email": user.Email,
		},
	})
}

// GetCurrentUser returns authenticated user's profile
func (h *UserHandler) GetCurrentUser(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var user entity.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.LogError(err, "GetCurrentUser find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch user")
	}

	// Don't return password hash
	user.Password = ""
	return c.JSON(user)
}

// ChangePassword updates authenticated user's password
func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var input struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := c.BodyParser(&input); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	var user entity.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		utils.LogError(err, "ChangePassword find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not fetch user")
	}

	if !utils.CheckPasswordHash(input.CurrentPassword, user.Password) {
		return utils.RespondWithError(c, fiber.StatusUnauthorized, "Current password is incorrect")
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		utils.LogError(err, "ChangePassword hash")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not process password")
	}

	if err := h.DB.Model(&user).Update("password", hashedPassword).Error; err != nil {
		utils.LogError(err, "ChangePassword update")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not update password")
	}

	return c.JSON(fiber.Map{"message": "Password updated successfully"})
}
