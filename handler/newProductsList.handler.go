package handler

import (
	"fmt"
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/model/request"
)

func GetAllNewProductList(ctx *fiber.Ctx) error {
	var items []entity.NewProductList
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdNewProductList(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.NewProductList
	err := database.DB.First(&item, "id = ?", itemId).Error
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{
			"message": "item not found",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    item,
	})
}

func AddToNewProductList(ctx *fiber.Ctx) error {
	newProduct := new(request.NewProductsListRequest)
	if err := ctx.BodyParser(newProduct); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(newProduct)
	if errValidate != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"message": "failed",
			"error":   errValidate.Error(),
		})
	}

	//	Validation Required Image
	file, errFile := ctx.FormFile("photo")
	if errFile != nil {

		log.Println("Error File = ", errFile)
	}
	filenameString := file.Filename
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/new-product-list/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	product := entity.NewProductList{
		Brand:    newProduct.Brand,
		Title:    newProduct.Title,
		Price:    newProduct.Price,
		Volume:   newProduct.Volume,
		Photo:    newProduct.Photo,
		Weight:   newProduct.Weight,
		Discount: newProduct.Discount,
	}

	errCreateSoap := database.DB.Create(&product).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    product,
	})
}

func DeleteFromNewProductList(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.NewProductList

	//	CHECK AVAILABLE USER
	err := database.DB.Debug().First(&item, "id=?", itemId).Error
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{
			"message": "user not found",
		})
	}

	errDelete := database.DB.Debug().Delete(&item).Error
	if errDelete != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "internal server error",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "item was deleted",
	})
}
