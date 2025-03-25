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

func GetAllToothpaste(ctx *fiber.Ctx) error {
	var items []entity.Toothpaste
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func CreateToothpaste(ctx *fiber.Ctx) error {
	toothpaste := new(request.ToothpasteRequest)
	if err := ctx.BodyParser(toothpaste); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(toothpaste)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/toothpaste/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newToothpaste := entity.Toothpaste{
		Brand:       toothpaste.Brand,
		Title:       toothpaste.Title,
		Price:       toothpaste.Price,
		Volume:      toothpaste.Volume,
		Quantity:    toothpaste.Quantity,
		Description: toothpaste.Description,
		Category:    toothpaste.Category,
		Color:       toothpaste.Color,
		Scent:       toothpaste.Scent,
		Flavor:      toothpaste.Flavor,
		Form:        toothpaste.Form,
		Benefits:    toothpaste.Benefits,
		Mfd:         toothpaste.Mfd,
		Exp:         toothpaste.Exp,
		Type:        toothpaste.Type,
		ModeOfUse:   toothpaste.ModeOfUse,
		Gender:      toothpaste.Gender,
		AgeRange:    toothpaste.AgeRange,
		Country:     toothpaste.Country,
		Rate:        toothpaste.Rate,
		Cqc:         toothpaste.Cqc,
		Photo:       filenameString,
		Weight:      toothpaste.Weight,
		Dimensions:  toothpaste.Dimensions,
		Ingredients: toothpaste.Ingredients,
		Company:     toothpaste.Company,
		Discount:    toothpaste.Discount,
	}

	errCreateSoap := database.DB.Create(&newToothpaste).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newToothpaste,
	})
}
