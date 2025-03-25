package handler

import (
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/mmirzaei559/back-end-cleanjoo/database"
	"github.com/mmirzaei559/back-end-cleanjoo/model/entity"
	"github.com/mmirzaei559/back-end-cleanjoo/model/request"
)

// func XCreateProduct(ctx *fiber.Ctx) error {

// 	var product entity.Product

// 	if err := ctx.BodyParser(&product); err != nil {
// 		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
// 	}

// 	//Create product in the database
// 	result := database.DB.Create(&product)

// 	if result.Error != nil {
// 		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create product"})
// 	}

// 	return ctx.JSON(product)
// }

func GetAllProducts(ctx *fiber.Ctx) error {
	var items []entity.Product
	result := database.DB.Debug().Find(&items)
	if result.Error != nil {
		log.Println(result.Error)
	}
	return ctx.JSON(items)
}

func GetByIdProduct(ctx *fiber.Ctx) error {
	itemId := ctx.Params("id")

	var item entity.Product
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

func CreateProduct(ctx *fiber.Ctx) error {
	product := new(request.ProductRequest)
	if err := ctx.BodyParser(product); err != nil {
		return err
	}

	// VALIDASI REQUEST
	validate := validator.New()
	errValidate := validate.Struct(product)
	if errValidate != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"message": "failed",
			"error":   errValidate.Error(),
		})
	}

	// //	Validation pic_2
	// pic_2, errFile := ctx.FormFile("pic_2")
	// if errFile != nil {
	// 	log.Println("Error File pic_2 = ", errFile)
	// }
	// pic_2_filenameString := pic_2.Filename
	// errSaveFile_2 := ctx.SaveFile(pic_2, fmt.Sprintf("./public/products/%s", pic_2_filenameString))
	// if errSaveFile_2 != nil {
	// 	log.Println("errSaveFile_2  = ", errSaveFile_2)
	// }
	// //	Validation pic_3
	// pic_3, errFile := ctx.FormFile("pic_3")
	// if errFile != nil {
	// 	log.Println("Error File pic_3 = ", errFile)
	// }
	// pic_3_filenameString := pic_3.Filename
	// errSaveFile_3 := ctx.SaveFile(pic_3, fmt.Sprintf("./public/products/%s", pic_3_filenameString))
	// if errSaveFile_3 != nil {
	// 	log.Println("errSaveFile_3  = ", errSaveFile_3)
	// }
	// //	Validation pic_4
	// pic_4, errFile := ctx.FormFile("pic_4")
	// if errFile != nil {
	// 	log.Println("Error File pic_4 = ", errFile)
	// }
	// pic_4_filenameString := pic_4.Filename
	// errSaveFile_4 := ctx.SaveFile(pic_4, fmt.Sprintf("./public/products/%s", pic_4_filenameString))
	// if errSaveFile_4 != nil {
	// 	log.Println("errSaveFile_4  = ", errSaveFile_4)
	// }

	newProduct := entity.Product{
		Brand:           product.Brand,
		Code:            product.Code,
		EnName:          product.EnName,
		FrName:          product.FrName,
		Price:           product.Price,
		UnitOfVolume:    product.UnitOfVolume,
		Quantity:        product.Quantity,
		NetContent:      product.NetContent,
		Weight:          product.Weight,
		PackCount:       product.PackCount,
		Description:     product.Description,
		Category:        product.Category,
		SubCategory:     product.SubCategory,
		Color:           product.Color,
		Scent:           product.Scent,
		Flavor:          product.Flavor,
		Form:            product.Form,
		Benefits:        product.Benefits,
		Mfd:             product.Mfd,
		Exp:             product.Exp,
		Type:            product.Type,
		ModeOfUse:       product.ModeOfUse,
		Gender:          product.Gender,
		AgeRange:        product.AgeRange,
		CountryOfOrigin: product.CountryOfOrigin,
		Rate:            product.Rate,
		Cqc:             product.Cqc,
		Dimensions:      product.Dimensions,
		Ingredients:     product.Ingredients,
		Composition:     product.Composition,
		Company:         product.Company,
		DiscountPercent: product.DiscountPercent,
		IsAlternative:   product.IsAlternative,
		IsRecommended:   product.IsRecommended,
		IsPopular:       product.IsPopular,
		IsBestSeller:    product.IsBestSeller,
		IsNew:           product.IsNew,
		IsOffer:         product.IsOffer,
		Photos:          product.Photos,
		Pic:             product.Pic,
	}

	errCreateSoap := database.DB.Create(&newProduct).Error
	if errCreateSoap != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"message": "failed to store data",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "success",
		"data":    newProduct,
	})
}

func DeleteProduct(ctx *fiber.Ctx) error {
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
