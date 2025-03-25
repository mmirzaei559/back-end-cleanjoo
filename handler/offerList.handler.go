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

func GetAllOfferList(ctx *fiber.Ctx) error {
	var items []entity.OfferList
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdOfferList(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.OfferList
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

func AddToOfferList(ctx *fiber.Ctx) error {
	offer := new(request.OfferListRequest)
	if err := ctx.BodyParser(offer); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(offer)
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
	errSaveFile := ctx.SaveFile(file, fmt.Sprintf("./public/photos/offer-list/%s", filenameString))
	if errSaveFile != nil {
		log.Println("errSaveFile  = ", errSaveFile)

	}
	newOffer := entity.OfferList{
		Brand:    offer.Brand,
		Title:    offer.Title,
		Price:    offer.Price,
		Volume:   offer.Volume,
		Photo:    offer.Photo,
		Weight:   offer.Weight,
		Discount: offer.Discount,
	}

	errCreateSoap := database.DB.Create(&newOffer).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newOffer,
	})
}

func DeleteFromOfferList(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")
	var item entity.OfferList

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
