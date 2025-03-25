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

func GetAllSerum(ctx *fiber.Ctx) error {
	var items []entity.Serum
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdSerum(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Serum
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

func CreateSerum(ctx *fiber.Ctx) error {
	serum := new(request.SoapRequest)
	if err := ctx.BodyParser(serum); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(serum)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/serum/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newSerum := entity.Serum{
		Brand:       serum.Brand,
		Title:       serum.Title,
		Price:       serum.Price,
		Volume:      serum.Volume,
		Quantity:    serum.Quantity,
		Description: serum.Description,
		Category:    serum.Category,
		Color:       serum.Color,
		Scent:       serum.Scent,
		Flavor:      serum.Flavor,
		Form:        serum.Form,
		Benefits:    serum.Benefits,
		Mfd:         serum.Mfd,
		Exp:         serum.Exp,
		Type:        serum.Type,
		ModeOfUse:   serum.ModeOfUse,
		Gender:      serum.Gender,
		AgeRange:    serum.AgeRange,
		Country:     serum.Country,
		Rate:        serum.Rate,
		Cqc:         serum.Cqc,
		Photo:       filenameString,
		Weight:      serum.Weight,
		Dimensions:  serum.Dimensions,
		Ingredients: serum.Ingredients,
		Company:     serum.Company,
		Discount:    serum.Discount,
	}

	errCreateSoap := database.DB.Create(&newSerum).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newSerum,
	})
}

func DeleteFromSerum(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.Serum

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
