package handler

import (
	"alirezaaminii.github.io/link-shortener/database"
	"alirezaaminii.github.io/link-shortener/internal/constants"
	"alirezaaminii.github.io/link-shortener/internal/utils"
	"alirezaaminii.github.io/link-shortener/models"
	"alirezaaminii.github.io/link-shortener/modules/link/dto"
	"github.com/gofiber/fiber/v2"
	"github.com/spf13/cast"
)

func CreateLink(c *fiber.Ctx) error {
	var input dto.CreateLinkDTO
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse request body",
		})
	}

	if errors := utils.ValidateStruct(input); errors != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"errors": errors,
		})
	}

	userID := cast.ToUint(c.Locals(constants.USER_ID_KEY))

	var shortCode string
	for {
		code := utils.GenerateRandomString(6)
		var codeCount int64
		database.DB.Model(&models.Link{}).Where("short_code = ?", code).Count(&codeCount)

		if codeCount == 0 {
			shortCode = code
			break
		}
	}

	link := &models.Link{
		OriginalURL: input.OriginalUrl,
		ShortCode:   shortCode,
		UserID:      userID,
		Visits:      0,
	}

	if result := database.DB.Create(&link); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Cannot create link",
			"error":   result.Error.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"short_code": link.ShortCode,
		"original":   link.OriginalURL,
	})
}

func DeleteLink(c *fiber.Ctx) error {
	id := cast.ToUint(c.Params("id"))
	userID := cast.ToUint(c.Locals(constants.USER_ID_KEY))

	var link models.Link
	database.DB.Where("id = ? AND user_id = ?", id, userID).First(&link)

	if link.ID == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Link not found",
		})
	}

	if result := database.DB.Delete(&link); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Cannot delete link",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Link deleted",
	})
}

func GetAllLinks(c *fiber.Ctx) error {
	userID := cast.ToUint(c.Locals(constants.USER_ID_KEY))

	var links []models.Link
	database.DB.Select("id, original_url, short_code, visits, created_at").Where("user_id = ?", userID).Find(&links)

	if len(links) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Link not found",
		})
	}

	var response []dto.LinkResponseDTO

	for _, link := range links {
		response = append(response, dto.LinkResponseDTO{
			ID:          link.ID,
			OriginalUrl: link.OriginalURL,
			ShortCode:   link.ShortCode,
			Visits:      link.Visits,
			CreatedAt:   link.CreatedAt,
		})
	}

	return c.JSON(response)
}

func RedirectToLink(c *fiber.Ctx) error {
	shortCode := c.Params("code")

	var link models.Link

	database.DB.Where(&models.Link{ShortCode: shortCode}).First(&link)

	if link.ID == 0 {
		return c.SendString("URL Not found")
	}

	database.DB.Model(&link).Update("visits", link.Visits+1)
	return c.Redirect(link.OriginalURL, fiber.StatusTemporaryRedirect)
}
