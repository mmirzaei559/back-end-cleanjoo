package middleware

import (
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
)

func AdminAuth(ctx *fiber.Ctx) error {
	token := ctx.Get("token")
	if token == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthenticated",
		})
	}

	claims, err := utils.DecodeToken(token)
	if err != nil {
		log.Println("err :: ", err)
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthenticated",
		})
	}

	AdminRole := os.Getenv("ADMIN_ROLE")

	role := claims["role"].(string)
	if role != AdminRole {
		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "forbidden access",
		})
	}

	// ctx.Locals("userInfo", claims)

	return ctx.Next()
}
func Auth(ctx *fiber.Ctx) error {
	token := ctx.Get("token")
	if token == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthenticated",
		})
	}

	claims, err := utils.DecodeToken(token)
	if err != nil {
		log.Println("err :: ", err)
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthenticated",
		})
	}
	role := claims["role"].(string)
	if role != "user" {
		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "forbidden access",
		})
	}

	// ctx.Locals("userInfo", claims)

	// userID := claims["id"].(int)
	userID := uint(claims["id"].(float64))
	ctx.Locals("userID", strconv.Itoa(int(userID)))
	log.Println("userID =====", userID)

	return ctx.Next()
}
