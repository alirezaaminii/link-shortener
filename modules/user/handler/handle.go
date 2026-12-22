package handler

import (
	"errors"
	"fmt"
	"strings"

	"alirezaaminii.github.io/link-shortener/database"
	"alirezaaminii.github.io/link-shortener/internal/constants"
	"alirezaaminii.github.io/link-shortener/internal/utils"
	"alirezaaminii.github.io/link-shortener/models"
	"alirezaaminii.github.io/link-shortener/modules/user/dto"
	"github.com/gofiber/fiber/v2"
	"github.com/spf13/cast"
	"gorm.io/gorm"
)

func GetProfile(c *fiber.Ctx) error {
	userID := cast.ToUint(c.Locals(constants.USER_ID_KEY))

	var user models.User
	database.DB.Where("id = ?", userID).First(&user)

	if user.ID == 0 {
		return c.JSON(fiber.Map{
			"message": "User Not Found",
		})
	}
	return c.JSON(fiber.Map{
		"id":         userID,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"email":      user.Email,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	})
}

func UpdateProfile(c *fiber.Ctx) error {
	userID := cast.ToUint(c.Locals(constants.USER_ID_KEY))
	if userID == 0 {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized Access")
	}

	var input dto.UpdateProfileDTO
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Cannot parse request body")
	}
	if input.FirstName == nil && input.LastName == nil {
		return fiber.NewError(fiber.StatusBadRequest, "Provide first_name or last_name")
	}
	if input.FirstName != nil {
		name := strings.TrimSpace(*input.FirstName)
		input.FirstName = &name
	}
	if input.LastName != nil {
		name := strings.TrimSpace(*input.LastName)
		input.LastName = &name
	}
	if validationErrors := utils.ValidateStruct(input); validationErrors != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"errors": validationErrors})
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "User Not Found")
		}
		return fmt.Errorf("load user: %w", err)
	}

	updates := map[string]interface{}{}
	if input.FirstName != nil {
		updates["first_name"] = *input.FirstName
	}
	if input.LastName != nil {
		updates["last_name"] = *input.LastName
	}
	result := database.DB.Model(&user).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("update user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "User Not Found")
	}
	return c.JSON(fiber.Map{
		"message": "Successfully Updated",
	})
}
