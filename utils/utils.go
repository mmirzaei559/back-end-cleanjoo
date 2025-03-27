package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

var (
	userJWTSecret  = []byte(os.Getenv("USER_JWT_SECRET"))
	adminJWTSecret = []byte(os.Getenv("ADMIN_JWT_SECRET"))
)

// PaginatedResponse structure for consistent paginated responses
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}

// PaginationParams holds pagination information
type PaginationParams struct {
	Page  int
	Limit int
}

type UserClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

type AdminClaims struct {
	AdminID    uint   `json:"admin_id"`
	Privileges string `json:"privileges"`
	jwt.RegisteredClaims
}

func GenerateUserJWT(userID uint) (string, error) {
	claims := UserClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(userJWTSecret)
}

func GenerateAdminJWT(adminID uint, privileges string) (string, error) {
	claims := AdminClaims{
		AdminID:    adminID,
		Privileges: privileges,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(adminJWTSecret)
}

func VerifyUserJWT(c *fiber.Ctx) (*UserClaims, error) {
	tokenString := extractToken(c)
	if tokenString == "" {
		return nil, fiber.ErrUnauthorized
	}

	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		return userJWTSecret, nil
	})

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}

func VerifyAdminJWT(c *fiber.Ctx) (*AdminClaims, error) {
	tokenString := extractToken(c)
	if tokenString == "" {
		return nil, fiber.ErrUnauthorized
	}

	token, err := jwt.ParseWithClaims(tokenString, &AdminClaims{}, func(token *jwt.Token) (interface{}, error) {
		return adminJWTSecret, nil
	})

	if claims, ok := token.Claims.(*AdminClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}

func extractToken(c *fiber.Ctx) string {
	bearer := c.Get("Authorization")
	if len(bearer) > 7 && bearer[:7] == "Bearer " {
		return bearer[7:]
	}
	return ""
}

// HashPassword generates a bcrypt hash of the password
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a password with its hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateRandomPassword generates a random password (for admin creation, password reset, etc.)
func GenerateRandomPassword(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	for i, b := range bytes {
		bytes[i] = charset[b%byte(len(charset))]
	}
	return string(bytes), nil
}

// GetPaginationParams extracts pagination parameters from the request
func GetPaginationParams(c *fiber.Ctx) PaginationParams {
	page := ParseIntDefault(c.Query("page", "1"), 1)
	limit := ParseIntDefault(c.Query("limit", "10"), 10)

	// Validate and adjust pagination parameters
	if page < 1 {
		page = 1
	}

	switch {
	case limit > 100:
		limit = 100
	case limit <= 0:
		limit = 10
	}

	return PaginationParams{
		Page:  page,
		Limit: limit,
	}
}

// CreatePaginatedResponse creates a standardized paginated response
func CreatePaginatedResponse(c *fiber.Ctx, data interface{}, total int64, page, limit int) *PaginatedResponse {
	totalPages := (int(total) + limit - 1) / limit // Calculate total pages

	return &PaginatedResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
}

// PaginationMiddleware adds pagination support to handlers
func PaginationMiddleware(c *fiber.Ctx) error {
	pagination := GetPaginationParams(c)
	c.Locals("pagination", pagination)
	return c.Next()
}

// ParseUint safely parses a string to uint with error handling
func ParseUint(s string) (uint, error) {
	val, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("failed to parse '%s' as uint: %w", s, err)
	}
	return uint(val), nil
}

// MustParseUint panics if parsing fails (use only in initialization)
func MustParseUint(s string) uint {
	val, err := ParseUint(s)
	if err != nil {
		panic(err)
	}
	return val
}

// ParseUintDefault parses a string to uint with default value on error
func ParseUintDefault(s string, defaultValue uint) uint {
	val, err := ParseUint(s)
	if err != nil {
		return defaultValue
	}
	return val
}

// ParseUintFromContext extracts and parses uint from Fiber context params
func ParseUintFromContext(c *fiber.Ctx, paramName string) (uint, error) {
	return ParseUint(c.Params(paramName))
}

// ParseUintFromContextDefault extracts uint with default value
func ParseUintFromContextDefault(c *fiber.Ctx, paramName string, defaultValue uint) uint {
	return ParseUintDefault(c.Params(paramName), defaultValue)
}

// ParseInt safely parses a string to int with error handling
func ParseInt(s string) (int, error) {
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return val, nil
}

// ParseIntDefault parses a string to int with default value on error
func ParseIntDefault(s string, defaultValue int) int {
	val, err := ParseInt(s)
	if err != nil {
		return defaultValue
	}
	return val
}

// ParseFloat64 safely parses a string to float64 with error handling
func ParseFloat64(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

// ParseFloat64Default parses a string to float64 with default value on error
func ParseFloat64Default(s string, defaultValue float64) float64 {
	val, err := ParseFloat64(s)
	if err != nil {
		return defaultValue
	}
	return val
}

// ParseBool safely parses a string to bool with error handling
func ParseBool(s string) (bool, error) {
	return strconv.ParseBool(strings.ToLower(s))
}

// ParseBoolDefault parses a string to bool with default value on error
func ParseBoolDefault(s string, defaultValue bool) bool {
	val, err := ParseBool(s)
	if err != nil {
		return defaultValue
	}
	return val
}

// ParseStringList parses a comma-separated string into a slice of strings
func ParseStringList(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

// ParseUintList parses a comma-separated string into a slice of uints
func ParseUintList(s string) ([]uint, error) {
	if s == "" {
		return []uint{}, nil
	}

	strItems := strings.Split(s, ",")
	items := make([]uint, 0, len(strItems))

	for _, str := range strItems {
		val, err := ParseUint(str)
		if err != nil {
			return nil, err
		}
		items = append(items, val)
	}

	return items, nil
}

// Logger is the application-wide logger instance
var Logger *log.Logger

func init() {
	Logger = log.New(os.Stdout, "[APP] ", log.LstdFlags|log.Lshortfile)
}

// LogError is a helper for consistent error logging
func LogError(err error, context ...string) {
	if err != nil {
		if len(context) > 0 {
			Logger.Printf("ERROR [%s]: %v", context[0], err)
		} else {
			Logger.Printf("ERROR: %v", err)
		}
	}
}

// GenerateRandomString generates a secure random string
func GenerateRandomString(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b)[:length], nil
}

func RespondWithError(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"error":   message,
	})
}

var validate = validator.New()

func init() {
	// Custom validation tags can be added here
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

// ValidateStruct validates a struct using its tags
func ValidateStruct(s interface{}) error {
	err := validate.Struct(s)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)
		firstError := validationErrors[0]

		// Format a user-friendly error message
		fieldName := firstError.StructField()
		jsonTag := strings.SplitN(reflect.TypeOf(s).Field(0).Tag.Get("json"), ",", 2)[0]
		if jsonTag != "" {
			fieldName = jsonTag
		}

		switch firstError.Tag() {
		case "required":
			return errors.New(fieldName + " is required")
		case "email":
			return errors.New("Invalid email format")
		case "min":
			return errors.New(fieldName + " must be at least " + firstError.Param() + " characters")
		// Add more cases as needed
		default:
			return errors.New("Invalid " + fieldName)
		}
	}
	return nil
}
