package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
)

type AuthHandler struct {
	DB *gorm.DB
}

type PasswordHandler struct {
	DB *gorm.DB
}

type AllHandlers struct {
	AuthHandler     *AuthHandler
	UserHandler     *UserHandler
	AdminHandler    *AdminHandler
	ProductHandler  *ProductHandler
	PasswordHandler *PasswordHandler
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// RegisterUser handles user registration
func (h *AuthHandler) RegisterUser(c *fiber.Ctx) error {
	type RegisterRequest struct {
		Email     string `json:"email" validate:"required,email"`
		Password  string `json:"password" validate:"required,min=8"`
		FirstName string `json:"first_name" validate:"required"`
		LastName  string `json:"last_name" validate:"required"`
	}

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	// Check if user exists
	var existingUser entity.User
	if err := h.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return utils.RespondWithError(c, fiber.StatusConflict, "Email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.LogError(err, "RegisterUser password hash")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not process password")
	}

	// Create user
	user := entity.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsAdmin:   false,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		utils.LogError(err, "RegisterUser create")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not create user")
	}

	// Generate JWT
	token, err := utils.GenerateUserJWT(user.UserID)
	if err != nil {
		utils.LogError(err, "RegisterUser JWT")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not generate token")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":         user.UserID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
		},
	})
}

// LoginUser handles user authentication
func (h *AuthHandler) LoginUser(c *fiber.Ctx) error {

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate the struct
	if err := utils.ValidateStruct(req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	var user entity.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.RespondWithError(c, fiber.StatusUnauthorized, "Invalid credentials")
		}
		utils.LogError(err, "LoginUser find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not authenticate")
	}

	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return utils.RespondWithError(c, fiber.StatusUnauthorized, "Invalid credentials")
	}

	token, err := utils.GenerateUserJWT(user.UserID)
	if err != nil {
		utils.LogError(err, "LoginUser JWT")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not generate token")
	}

	// Don't return password hash in user data
	user.Password = ""

	return c.JSON(fiber.Map{
		"token": token,
		"user":  user,
	})
}

// RequestPasswordReset handles password reset requests
func (h *PasswordHandler) RequestPasswordReset(c *fiber.Ctx) error {
	type RequestReset struct {
		Email string `json:"email" validate:"required,email"`
	}

	var req RequestReset
	if err := c.BodyParser(&req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request format")
	}

	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	var user entity.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		// Security: Don't reveal if user doesn't exist
		if err == gorm.ErrRecordNotFound {
			return c.JSON(fiber.Map{
				"message": "If this email exists, a reset link has been sent",
			})
		}
		utils.LogError(err, "RequestPasswordReset find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not process request")
	}

	// Create reset token
	token := entity.PasswordResetToken{
		UserID:    user.UserID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	if err := h.DB.Create(&token).Error; err != nil {
		utils.LogError(err, "RequestPasswordReset create")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not create reset token")
	}

	// In production: Send email with reset link
	// utils.SendResetEmail(user.Email, token.Token)

	return c.JSON(fiber.Map{
		"message": "If this email exists, a reset link has been sent",
		// Development only:
		"token": token.Token,
	})
}

// ResetPassword handles password reset with token
func (h *PasswordHandler) ResetPassword(c *fiber.Ctx) error {
	type ResetRequest struct {
		Token       string `json:"token" validate:"required"`
		NewPassword string `json:"new_password" validate:"required,min=8"`
	}

	var req ResetRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid request format")
	}

	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return utils.RespondWithError(c, fiber.StatusBadRequest, err.Error())
	}

	// Verify token
	var token entity.PasswordResetToken
	if err := h.DB.Where("token = ? AND expires_at > ?", req.Token, time.Now()).
		First(&token).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return utils.RespondWithError(c, fiber.StatusBadRequest, "Invalid or expired token")
		}
		utils.LogError(err, "ResetPassword token find")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not verify token")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		utils.LogError(err, "ResetPassword hash")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not process password")
	}

	// Update password
	if err := h.DB.Model(&entity.User{}).
		Where("user_id = ?", token.UserID).
		Update("password", hashedPassword).Error; err != nil {
		utils.LogError(err, "ResetPassword update")
		return utils.RespondWithError(c, fiber.StatusInternalServerError, "Could not update password")
	}

	// Delete used token
	if err := h.DB.Delete(&token).Error; err != nil {
		utils.LogError(err, "ResetPassword token delete")
		// Continue despite error since password was updated
	}

	return c.JSON(fiber.Map{
		"message": "Password has been reset successfully",
	})
}
