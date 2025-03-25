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

func GetAllSoap(ctx *fiber.Ctx) error {
	var items []entity.Soap
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdSoap(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Soap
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

func CreateSoap(ctx *fiber.Ctx) error {
	soap := new(request.SoapRequest)
	if err := ctx.BodyParser(soap); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(soap)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/soap/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newSoap := entity.Soap{
		Brand:       soap.Brand,
		Title:       soap.Title,
		Price:       soap.Price,
		Volume:      soap.Volume,
		Quantity:    soap.Quantity,
		Description: soap.Description,
		Category:    soap.Category,
		Color:       soap.Color,
		Scent:       soap.Scent,
		Flavor:      soap.Flavor,
		Form:        soap.Form,
		Benefits:    soap.Benefits,
		Mfd:         soap.Mfd,
		Exp:         soap.Exp,
		Type:        soap.Type,
		ModeOfUse:   soap.ModeOfUse,
		Gender:      soap.Gender,
		AgeRange:    soap.AgeRange,
		Country:     soap.Country,
		Rate:        soap.Rate,
		Cqc:         soap.Cqc,
		Photo:       filenameString,
		Weight:      soap.Weight,
		Dimensions:  soap.Dimensions,
		Ingredients: soap.Ingredients,
		Company:     soap.Company,
		Discount:    soap.Discount,
	}

	errCreateSoap := database.DB.Create(&newSoap).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newSoap,
	})
}

func DeleteFromSoap(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.Soap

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
