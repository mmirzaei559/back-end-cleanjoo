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

func GetAllMask(ctx *fiber.Ctx) error {
	var items []entity.Mask
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdMask(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Mask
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

func CreateMask(ctx *fiber.Ctx) error {
	mask := new(request.MaskRequest)
	if err := ctx.BodyParser(mask); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(mask)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/mask/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newMask := entity.Mask{
		Brand:       mask.Brand,
		Title:       mask.Title,
		Price:       mask.Price,
		Volume:      mask.Volume,
		Quantity:    mask.Quantity,
		Description: mask.Description,
		Category:    mask.Category,
		Color:       mask.Color,
		Scent:       mask.Scent,
		Flavor:      mask.Flavor,
		Form:        mask.Form,
		Benefits:    mask.Benefits,
		Mfd:         mask.Mfd,
		Exp:         mask.Exp,
		Type:        mask.Type,
		ModeOfUse:   mask.ModeOfUse,
		Gender:      mask.Gender,
		AgeRange:    mask.AgeRange,
		Country:     mask.Country,
		Rate:        mask.Rate,
		Cqc:         mask.Cqc,
		Photo:       filenameString,
		Weight:      mask.Weight,
		Dimensions:  mask.Dimensions,
		Ingredients: mask.Ingredients,
		Company:     mask.Company,
		Discount:    mask.Discount,
	}

	errCreateSoap := database.DB.Create(&newMask).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newMask,
	})
}

func DeleteFromMask(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.Mask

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
