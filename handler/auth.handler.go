package handler

import (
	"log"
	// "os"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/model/request"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
)

func Login(ctx *fiber.Ctx) error {
	loginRequest := new(request.LoginRequest)
	if err := ctx.BodyParser(loginRequest); err != nil {
		return err
	}
	log.Println(loginRequest)

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(loginRequest)
	if errValidate != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"message": "failed",
			"error":   errValidate.Error(),
		})
	}

	//	CHECK AVAILABLE USER
	var user entity.User
	err := database.DB.First(&user, "phone = ?", loginRequest.Phone).Error

	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"type":      "wrong",
			"error":     "wrong credential",
			"status":    fiber.StatusUnauthorized,
			"errorTime": time.Now(),
		})
	}

	//	CHECK VALIDATION PASSWORD
	isValid := utils.CheckPasswordHash(loginRequest.Password, user.Password)
	if !isValid {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"type":      "wrong",
			"error":     "wrong credential",
			"status":    fiber.StatusUnauthorized,
			"errorTime": time.Now(),
		})
	}

	// AdminRole := os.Getenv("ADMIN_ROLE")
	// AdminEmail := os.Getenv("ADMIN_EMAIL")

	//	GENERATE JWT
	claims := jwt.MapClaims{}
	claims["id"] = user.ID
	claims["first_name"] = user.FirstName
	claims["last_name"] = user.LastName
	claims["email"] = user.Email
	claims["exp"] = time.Now().Add(time.Minute * 60).Unix()
	// if user.Email == AdminEmail {
	// 	claims["role"] = AdminRole
	// } else {
	// 	claims["role"] = "user"
	// }

	token, errGenerateToken := utils.GenerateToken(&claims)
	if errGenerateToken != nil {
		log.Println(errGenerateToken)
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "GenerateToken - wrong credential",
		})
	}

	ctx.Set("Content-Type", "application/json; charset=utf-8")

	return ctx.JSON(fiber.Map{
		"token":   token,
		"key":     "User",
		"type":    "login",
		"message": "user login successfully",
		"status":  fiber.StatusOK,
	})
}

func Register(ctx *fiber.Ctx) error {
	user := new(request.UserCreateRequest)
	if err := ctx.BodyParser(user); err != nil {
		return err
	}

	// VALIDATE DATA REQUEST
	validate := validator.New()
	errValidate := validate.Struct(user)
	if errValidate != nil {

		if strings.Contains(errValidate.Error(), "'FirstName' failed on the 'required'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "FirstName",
				"type":  "required",
				"error": "a value for the First Name field is required",
			})
		}
		if strings.Contains(errValidate.Error(), "'LastName' failed on the 'required'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "LastName",
				"type":  "required",
				"error": "a value for the Last Name field is required",
			})
		}
		if strings.Contains(errValidate.Error(), "'Email' failed on the 'required'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "Email",
				"type":  "required",
				"error": "a value for the Email field is required",
			})
		}
		if strings.Contains(errValidate.Error(), "'Email' failed on the 'email'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "Email",
				"type":  "email pattern",
				"error": "Invalid value for email",
			})
		}
		if strings.Contains(errValidate.Error(), "'Password' failed on the 'required'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "Password",
				"type":  "required",
				"error": "a value for the Password field is required",
			})
		}
		if strings.Contains(errValidate.Error(), "'Password' failed on the 'min'") || strings.Contains(errValidate.Error(), "'Password' failed on the 'max'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "Password",
				"type":  "Password pattern",
				"error": "Invalid value for Password",
			})
		}
		if strings.Contains(errValidate.Error(), "'Phone' failed on the 'required'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "Phone",
				"type":  "required",
				"error": "a value for the Phone number field is required",
			})
		}
		if strings.Contains(errValidate.Error(), "'Phone' failed on the 'min'") || strings.Contains(errValidate.Error(), "'Phone' failed on the 'max'") {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"key":   "Phone",
				"type":  "Phone pattern",
				"error": "Invalid value for Phone number",
			})
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"key":   "failed",
			"type":  "undefined",
			"error": errValidate.Error(),
		})
	}

	// CHECK AVAILABLE USER

	var isEmailUserExist entity.User
	var isPhoneUserExist entity.User

	errCheckEmail := database.DB.First(&isEmailUserExist, "email = ?", user.Email).Error
	errCheckPhone := database.DB.First(&isPhoneUserExist, "phone = ?", user.Phone).Error

	if errCheckEmail == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"key":       "Email",
			"type":      "duplicate",
			"error":     "user already exist",
			"status":    fiber.StatusBadRequest,
			"errorTime": time.Now(),
		})
	}

	if errCheckPhone == nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"key":       "Phone",
			"type":      "duplicate",
			"error":     "user already exist",
			"status":    fiber.StatusBadRequest,
			"errorTime": time.Now(),
		})
	}

	newUser := entity.User{
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Phone:     user.Phone,
		Address:   user.Address,
	}

	hashedPassword, err := utils.HashingPassword(user.Password)
	if err != nil {
		log.Println(err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"key":   "Password",
			"type":  "hash",
			"error": "internal server error",
		})
	}

	newUser.Password = hashedPassword

	errCreateUser := database.DB.Create(&newUser).Error
	if errCreateUser != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"key":   "User",
			"type":  "create",
			"error": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"key":     "User",
		"type":    "create",
		"message": "user created successfully",
		"data":    newUser,
	})
}
