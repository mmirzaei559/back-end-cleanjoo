package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/database/migration"
	"github.com/mmirzaei559/back-end-cleanjoo/handler"
	"github.com/mmirzaei559/back-end-cleanjoo/route"
	"github.com/mmirzaei559/back-end-cleanjoo/utils"
)

func main() {

	// Initialize logger
	utils.Logger.Println("Starting application...")

	//	INITIAL DATABASE
	database.DatabaseInit()
	//	RUN MIGRATION
	migration.RunMigration()

	app := fiber.New()

	// INITIAL ROUTE
	route.SetupRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	errListen := app.Listen(":" + port)
	if errListen != nil {
		log.Println("Fail to listen go fiber server")
		os.Exit(1)
	}

	handlers := &handler.AllHandlers{
		AuthHandler:     &handler.AuthHandler{DB: database.DB},
		UserHandler:     &handler.UserHandler{DB: database.DB},
		AdminHandler:    &handler.AdminHandler{DB: database.DB},
		ProductHandler:  &handler.ProductHandler{DB: database.DB},
		PasswordHandler: &handler.PasswordHandler{DB: database.DB},
	}

	// Setup all routes
	route.SetupAllRoutes(app, handlers)

	// Start server
	utils.Logger.Println("Server starting on :3000")
	if err := app.Listen(":3000"); err != nil {
		utils.Logger.Fatalf("Server failed to start: %v", err)
	}
}
