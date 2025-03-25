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

func GetAllOintment(ctx *fiber.Ctx) error {
	var items []entity.Ointment
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdOintment(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Ointment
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
func CreateOintment(ctx *fiber.Ctx) error {
	ointment := new(request.OintmentRequest)
	if err := ctx.BodyParser(ointment); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(ointment)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/ointment/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newOintment := entity.Soap{
		Brand:       ointment.Brand,
		Title:       ointment.Title,
		Price:       ointment.Price,
		Volume:      ointment.Volume,
		Quantity:    ointment.Quantity,
		Description: ointment.Description,
		Category:    ointment.Category,
		Color:       ointment.Color,
		Scent:       ointment.Scent,
		Flavor:      ointment.Flavor,
		Form:        ointment.Form,
		Benefits:    ointment.Benefits,
		Mfd:         ointment.Mfd,
		Exp:         ointment.Exp,
		Type:        ointment.Type,
		ModeOfUse:   ointment.ModeOfUse,
		Gender:      ointment.Gender,
		AgeRange:    ointment.AgeRange,
		Country:     ointment.Country,
		Rate:        ointment.Rate,
		Cqc:         ointment.Cqc,
		Photo:       filenameString,
		Weight:      ointment.Weight,
		Dimensions:  ointment.Dimensions,
		Ingredients: ointment.Ingredients,
		Company:     ointment.Company,
		Discount:    ointment.Discount,
	}

	errCreateSoap := database.DB.Create(&newOintment).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newOintment,
	})
}

func DeleteFromOintment(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.Ointment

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
