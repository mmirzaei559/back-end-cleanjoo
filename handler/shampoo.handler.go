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

func GetAllShampoo(ctx *fiber.Ctx) error {
	var items []entity.Shampoo
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdShampoo(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Shampoo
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

func CreateShampoo(ctx *fiber.Ctx) error {
	shampoo := new(request.ShampooRequest)
	if err := ctx.BodyParser(shampoo); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(shampoo)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/shampoo/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newShampoo := entity.Shampoo{
		Brand:       shampoo.Brand,
		Title:       shampoo.Title,
		Price:       shampoo.Price,
		Volume:      shampoo.Volume,
		Quantity:    shampoo.Quantity,
		Description: shampoo.Description,
		Category:    shampoo.Category,
		Color:       shampoo.Color,
		Scent:       shampoo.Scent,
		Flavor:      shampoo.Flavor,
		Form:        shampoo.Form,
		Benefits:    shampoo.Benefits,
		Mfd:         shampoo.Mfd,
		Exp:         shampoo.Exp,
		Type:        shampoo.Type,
		ModeOfUse:   shampoo.ModeOfUse,
		Gender:      shampoo.Gender,
		AgeRange:    shampoo.AgeRange,
		Country:     shampoo.Country,
		Rate:        shampoo.Rate,
		Cqc:         shampoo.Cqc,
		Photo:       filenameString,
		Weight:      shampoo.Weight,
		Dimensions:  shampoo.Dimensions,
		Ingredients: shampoo.Ingredients,
		Company:     shampoo.Company,
		Discount:    shampoo.Discount,
	}

	errCreateSoap := database.DB.Create(&newShampoo).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newShampoo,
	})
}

func DeleteFromShampoo(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.Shampoo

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
