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

func GetAllCream(ctx *fiber.Ctx) error {
	var items []entity.Cream
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdCream(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Cream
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

func CreateCream(ctx *fiber.Ctx) error {
	cream := new(request.CreamRequest)
	if err := ctx.BodyParser(cream); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(cream)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/cream/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newCream := entity.Cream{
		Brand:       cream.Brand,
		Title:       cream.Title,
		Price:       cream.Price,
		Volume:      cream.Volume,
		Quantity:    cream.Quantity,
		Description: cream.Description,
		Category:    cream.Category,
		Color:       cream.Color,
		Scent:       cream.Scent,
		Flavor:      cream.Flavor,
		Form:        cream.Form,
		Benefits:    cream.Benefits,
		Mfd:         cream.Mfd,
		Exp:         cream.Exp,
		Type:        cream.Type,
		ModeOfUse:   cream.ModeOfUse,
		Gender:      cream.Gender,
		AgeRange:    cream.AgeRange,
		Country:     cream.Country,
		Rate:        cream.Rate,
		Cqc:         cream.Cqc,
		Photo:       filenameString,
		Weight:      cream.Weight,
		Dimensions:  cream.Dimensions,
		Ingredients: cream.Ingredients,
		Company:     cream.Company,
		Discount:    cream.Discount,
	}

	errCreateSoap := database.DB.Create(&newCream).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newCream,
	})
}

func DeleteFromCream(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.Cream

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
