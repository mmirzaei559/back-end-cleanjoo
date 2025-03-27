package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
)

// JWT Middleware for e-commerce users
func UserAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, err := utils.VerifyUserJWT(c)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Invalid or expired token",
			})
		}

		var user entity.User
		if err := database.DB.First(&user, claims.UserID).Error; err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "User not found",
				"message": "Account may have been deleted",
			})
		}

		c.Locals("user", user)
		return c.Next()
	}
}

func AdminAuth(requiredPrivileges ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, err := utils.VerifyAdminJWT(c)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Admin access required",
			})
		}

		var admin entity.Admin
		if err := database.DB.Preload("User").First(&admin, claims.AdminID).Error; err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Admin not found",
				"message": "Account may have been deleted",
			})
		}

		// Check privileges if any required
		if len(requiredPrivileges) > 0 {
			hasPrivilege := false
			for _, priv := range requiredPrivileges {
				if admin.Privileges == priv || admin.Privileges == "full" {
					hasPrivilege = true
					break
				}
			}
			if !hasPrivilege {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error":   "Forbidden",
					"message": "Insufficient privileges",
				})
			}
		}

		c.Locals("admin", admin)
		c.Locals("privileges", admin.Privileges)
		return c.Next()
	}
}

// func AdminAuth(ctx *fiber.Ctx) error {
// 	token := ctx.Get("token")
// 	if token == "" {
// 		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
// 			"message": "unauthenticated",
// 		})
// 	}

// 	claims, err := database.DecodeToken(token)
// 	if err != nil {
// 		log.Println("err :: ", err)
// 		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
// 			"message": "unauthenticated",
// 		})
// 	}

// 	AdminRole := os.Getenv("ADMIN_ROLE")

// 	role := claims["role"].(string)
// 	if role != AdminRole {
// 		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
// 			"message": "forbidden access",
// 		})
// 	}

// 	// ctx.Locals("userInfo", claims)

// 	return ctx.Next()
// }
// func Auth(ctx *fiber.Ctx) error {
// 	token := ctx.Get("token")
// 	if token == "" {
// 		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
// 			"message": "unauthenticated",
// 		})
// 	}

// 	claims, err := database.DecodeToken(token)
// 	if err != nil {
// 		log.Println("err :: ", err)
// 		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
// 			"message": "unauthenticated",
// 		})
// 	}
// 	role := claims["role"].(string)
// 	if role != "user" {
// 		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
// 			"message": "forbidden access",
// 		})
// 	}

// 	// ctx.Locals("userInfo", claims)

// 	// userID := claims["id"].(int)
// 	userID := uint(claims["id"].(float64))
// 	ctx.Locals("userID", strconv.Itoa(int(userID)))
// 	log.Println("userID =====", userID)

// 	return ctx.Next()
// }
