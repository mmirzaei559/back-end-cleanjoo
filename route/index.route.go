package route

import (
	"github.com/mmirzaei559/back-end-cleanjoo/config"
	"github.com/mmirzaei559/back-end-cleanjoo/handler"
	"github.com/mmirzaei559/back-end-cleanjoo/middleware"

	"github.com/gofiber/fiber/v2"
)

func RouteInit(app *fiber.App) {
	// API GROUPS:
	baseAPI := app.Group("/api/v1")

	signUp := baseAPI.Group("/sign-up")
	login := baseAPI.Group("/login")
	products := baseAPI.Group("/products")
	orders := baseAPI.Group("/orders")
	users := baseAPI.Group("/users")

	// USER
	users.Get("", middleware.AdminAuth, handler.GetAllUser)
	users.Get("/:id", middleware.AdminAuth, handler.GetByIdUser)
	users.Delete("/:id", middleware.AdminAuth, handler.DeleteUser)

	// AUTH
	signUp.Post("", handler.Register)
	login.Post("", handler.Login)

	// PRODUCTS
	products.Get("", handler.GetAllProducts)                             // GetAll PRODUCT
	products.Post("", middleware.AdminAuth, handler.CreateProduct)       // CREATE PRODUCT
	products.Delete("/:id", middleware.AdminAuth, handler.DeleteProduct) // DELETE PRODUCT

	// BEST SELLER LIST
	products.Get("/best-seller-list", handler.GetBestSellerList) // GetAll BEST SELLERS LIST

	// ORDERS
	orders.Post("", middleware.Auth, handler.CreateOrder)      // CREATE ORDER
	orders.Get("", middleware.AdminAuth, handler.GetAllOrders) // GET ORDERS

	// STATIC
	baseAPI.Static("/public", config.ProjectRootPath+"/public")
	baseAPI.Static("/public", "./public")

	// r.Post("/best-seller-list", middleware.AdminAuth, handler.AddToBestSellerList) // ADD TO BEST SELLERS LIST
	// r.Post("/blog", middleware.AdminAuth, handler.CreatePost)                      // CREATE BLOG POST
	// r.Post("/category", middleware.AdminAuth, handler.AddToCategory)               // ADD To Category
	// r.Post("/products/cream", middleware.AdminAuth, handler.CreateCream)           // CREATE CREAM
	// r.Post("/products/mask", middleware.AdminAuth, handler.CreateMask)             // CREATE MASK
	// r.Post("/new-product-list", middleware.AdminAuth, handler.AddToNewProductList) // ADD TO NEW PRODUCT LIST
	// r.Post("/offer-list", middleware.AdminAuth, handler.AddToOfferList)            // ADD TO OFFER LIST
	// r.Post("/products/ointment", middleware.AdminAuth, handler.CreateOintment)     // CREATE OINTMENT
	// r.Post("/products/soap", middleware.AdminAuth, handler.CreateSoap)             // CREATE SOAP
	// r.Post("/products/serum", middleware.AdminAuth, handler.CreateSerum)           // CREATE SERUM
	// r.Post("/products/shampoo", middleware.AdminAuth, handler.CreateShampoo)       // CREATE SHAMPOO

	// DELETE PRODUCTS

	// r.Delete("/best-seller-list/:id", middleware.AdminAuth, handler.DeleteFromBestSellerList) // DELETE FROM BEST SELLER LIST
	// r.Delete("/best-seller-list/:id", middleware.AdminAuth, handler.DeleteFromBestSellerList) // DELETE FROM BEST SELLER LIST
	// r.Delete("/blog/:id", middleware.AdminAuth, handler.DeleteFromBlog)                       // DELETE BLOG POST
	// r.Delete("/category/:id", middleware.AdminAuth, handler.DeleteFromCategory)               // DELETE FROM Category
	// r.Delete("/products/cream/:id", middleware.AdminAuth, handler.DeleteFromCream)            // DELETE CREAM
	// r.Delete("/products/mask/:id", middleware.AdminAuth, handler.DeleteFromMask)              // DELETE MASK
	// r.Delete("/new-product-list/:id", middleware.AdminAuth, handler.DeleteFromNewProductList) // DELETE FROM PRODUCT LIST
	// r.Delete("/offer-list/:id", middleware.AdminAuth, handler.DeleteFromOfferList)            // DELETE FROM OFFER LIST
	// r.Delete("/products/ointment/:id", middleware.AdminAuth, handler.DeleteFromOintment)      // DELETE OINTMENT
	// r.Delete("/products/soap/:id", middleware.AdminAuth, handler.DeleteFromSoap)              // DELETE SOAP
	// r.Delete("/products/serum/:id", middleware.AdminAuth, handler.DeleteFromSerum)            // DELETE SERUM
	// r.Delete("/products/shampoo/:id", middleware.AdminAuth, handler.DeleteFromShampoo)        // DELETE SHAMPOO

	// -----------------------------------------------------------------------//

	// GET ALL PRODUCTS
	// r.Get("/products/get-all", handler.GetAllProducts) // GetAll PRODUCT

	// r.Get("/best-seller-list/get-all", handler.GetAllBestSellerList) // GetAll BEST SELLERS LIST
	// r.Get("/blog/get-all", handler.GetAllPost)                       // GetAll BLOG POST
	// r.Get("/category/get-all", handler.GetAllCategory)               // GetAll Category
	// r.Get("/products/cream/get-all", handler.GetAllCream)            // GetAll CREAM
	// r.Get("/products/mask/get-all", handler.GetAllMask)              // GetAll MASK
	// r.Get("/new-product-list/get-all", handler.GetAllNewProductList) // GetAll NEW PRODUCT LIST
	// r.Get("/offer-list/get-all", handler.GetAllOfferList)            // GetAll OFFER LIST
	// r.Get("/products/ointment/get-all", handler.GetAllOintment)      // GetAll OINTMENT
	// r.Get("/products/soap/get-all", handler.GetAllSoap)              // GetAll SOAP
	// r.Get("/products/serum/get-all", handler.GetAllSerum)            // GetAll SERUM
	// r.Get("/products/shampoo/get-all", handler.GetAllShampoo)        // GetAll SHAMPOO

	// GET BY ID PRODUCTS
	// r.Get("/products/:productId", handler.GetByIdProduct) // Get BY ID PRODUCT

	// r.Get("/best-seller-list/:id", handler.GetByIdBestSellerList) // Get BY ID BEST SELLERS LIST
	// r.Get("/blog/:id", handler.GetByIdPost)                       // Get BY ID BLOG POST
	// r.Get("/category/:id", handler.GetByIdCategory)               // Get BY ID Category
	// r.Get("/products/cream/:id", handler.GetByIdCream)            // Get BY ID CREAM
	// r.Get("/products/mask/:id", handler.GetByIdMask)              // Get BY ID MASK
	// r.Get("/new-product-list/:id", handler.GetByIdNewProductList) // Get BY ID NEW PRODUCT LIST
	// r.Get("/offer-list/:id", handler.GetByIdOfferList)            // Get BY ID OFFER LIST
	// r.Get("/products/ointment/:id", handler.GetByIdOintment)      // Get BY ID OINTMENT
	// r.Get("/products/soap/:id", handler.GetByIdSoap)              // Get BY ID SOAP
	// r.Get("/products/serum/:id", handler.GetByIdSerum)            // Get BY ID SERUM
	// r.Get("/products/shampoo/:id", handler.GetByIdShampoo)        // Get BY ID SHAMPOO
	// -----------------------------------------------------------------------//

	// -----------------------------------------------------------------------//

	// -----------------------------------------------------------------------//

	// r.Put("/user/:id", middleware.Auth, handler.UserUpdateProfile)
	// r.Put("/user/:id/update-email", middleware.Auth, handler.UserUpdateEmail)

	// -----------------------------------------------------------------------//

}
