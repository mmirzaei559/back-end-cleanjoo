package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/handler"
	"github.com/mmirzaei559/back-end-cleanjoo/middleware"
)

// SetupAllRoutes initializes all application routes with dependency injection
func SetupAllRoutes(app *fiber.App, h *handler.AllHandlers) {
	setupAuthRoutes(app, h.AuthHandler)
	setupUserRoutes(app, h.UserHandler)
	setupAdminRoutes(app, h.AdminHandler)
	setupProductRoutes(app, h.ProductHandler)
	setupPasswordRoutes(app, h.PasswordHandler)
}

func setupAuthRoutes(app *fiber.App, authHandler *handler.AuthHandler) {
	auth := app.Group("/auth")
	{
		// Public auth endpoints
		auth.Post("/login", authHandler.LoginUser)       // replaces handler.UserLogin
		auth.Post("/register", authHandler.RegisterUser) // replaces handler.CreateUser
	}
}

func setupUserRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	users := app.Group("/users")
	{
		// Public endpoints
		users.Post("/", userHandler.CreateUser)
		users.Post("/login", userHandler.LoginUser)

		// Authenticated endpoints
		authUsers := users.Group("", middleware.UserAuth())
		{
			authUsers.Get("/me", userHandler.GetCurrentUser) // replaces handler.GetUserProfile
			authUsers.Put("/me", userHandler.UpdateUser)     // replaces handler.UpdateUserProfile
			authUsers.Put("/password", userHandler.ChangePassword)
			authUsers.Get("/address", userHandler.GetUserAddress)
			authUsers.Put("/address", userHandler.UpdateUserAddress)
		}
	}
}

func setupAdminRoutes(app *fiber.App, adminHandler *handler.AdminHandler) {
	admin := app.Group("/admin")
	{
		// Public admin endpoints
		admin.Post("/login", adminHandler.AdminLogin)

		// Protected admin endpoints
		protected := admin.Group("", middleware.AdminAuth("full"))
		{
			protected.Post("/users", adminHandler.CreateAdminUser)
			protected.Get("/users", adminHandler.GetAllUsers)
			// protected.Get("/users/:id", adminHandler.GetUser)
			protected.Get("/products", adminHandler.GetAllProducts)
		}
	}
}

func setupProductRoutes(app *fiber.App, productHandler *handler.ProductHandler) {
	// products := app.Group("/products")
	// {
	// 	// Public endpoints
	// 	// products.Get("/", productHandler.GetAllProducts)
	// 	// products.Get("/:id", productHandler.GetProduct)

	// 	// Admin endpoints
	// 	adminProducts := products.Group("", middleware.AdminAuth("full"))
	// 	{
	// 		adminProducts.Post("/", productHandler.CreateProduct)
	// 		adminProducts.Put("/:id", productHandler.UpdateProduct)
	// 	}
	// }
}

func setupPasswordRoutes(app *fiber.App, passwordHandler *handler.PasswordHandler) {
	password := app.Group("/password")
	{
		password.Post("/request", passwordHandler.RequestPasswordReset)
		password.Post("/reset", passwordHandler.ResetPassword)
		// password.Put("/change", middleware.UserAuth(), passwordHandler.ChangePassword)
	}
}

// SetupRoutes provides backward-compatible route configuration
// Deprecated: Consider migrating to the handler-specific route setups
func SetupRoutes(app *fiber.App) {
	// E-commerce API group
	// ecommerce := app.Group("/api/v1")
	// {
	// 	ecommerce.Post("/login", handler.UserLogin)
	// 	ecommerce.Post("/register", handler.CreateUser)

	// 	// Authenticated routes
	// 	userRoutes := ecommerce.Group("", middleware.UserAuth())
	// 	{
	// 		userRoutes.Get("/profile", handler.GetUserProfile)
	// 		userRoutes.Put("/profile", handler.UpdateUserProfile)
	// 	}
	// }

	// Dashboard API group
	// dashboard := app.Group("/dashboard/v1")
	// {
	// 	dashboard.Post("/admin/login", handler.AdminLogin)

	// 	// Admin authenticated routes
	// 	adminRoutes := dashboard.Group("", middleware.AdminAuth("full"))
	// 	{
	// 		adminRoutes.Post("/products", handler.CreateProduct)
	// 		adminRoutes.Put("/products/:id", handler.UpdateProduct)
	// 		adminRoutes.Post("/admins", handler.CreateAdminUser)
	// 	}
	// }
}

// func RouteInit(app *fiber.App) {
// 	// API GROUPS:
// 	baseAPI := app.Group("/api/v1")

// 	signUp := baseAPI.Group("/sign-up")
// 	login := baseAPI.Group("/login")
// 	products := baseAPI.Group("/products")
// 	orders := baseAPI.Group("/orders")
// 	users := baseAPI.Group("/users")

// 	// USER
// 	users.Get("", middleware.AdminAuth, handler.GetAllUser)
// 	users.Get("/:id", middleware.AdminAuth, handler.GetByIdUser)
// 	users.Delete("/:id", middleware.AdminAuth, handler.DeleteUser)

// 	// AUTH
// 	signUp.Post("", handler.Register)
// 	login.Post("", handler.Login)

// 	// PRODUCTS
// 	products.Get("", handler.GetAllProducts)                             // GetAll PRODUCT
// 	products.Post("", middleware.AdminAuth, handler.CreateProduct)       // CREATE PRODUCT
// 	products.Delete("/:id", middleware.AdminAuth, handler.DeleteProduct) // DELETE PRODUCT

// 	// ORDERS
// 	orders.Post("", middleware.Auth, handler.CreateOrder)      // CREATE ORDER
// 	orders.Get("", middleware.AdminAuth, handler.GetAllOrders) // GET ORDERS

// 	// STATIC
// 	baseAPI.Static("/public", config.ProjectRootPath+"/public")
// 	baseAPI.Static("/public", "./public")
// }
