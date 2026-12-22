package handler

import (
	"alirezaaminii.github.io/link-shortener/database"
	"alirezaaminii.github.io/link-shortener/internal/utils"
	"alirezaaminii.github.io/link-shortener/models"
	"alirezaaminii.github.io/link-shortener/modules/auth/dto"
	"github.com/gofiber/fiber/v2"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	var input dto.RegisterDTO
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot Parse JSON",
		})
	}

	if errors := utils.ValidateStruct(input); errors != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"errors": errors,
		})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cannot Generate Password",
		})
	}
	user := models.User{FirstName: input.FirstName, LastName: input.LastName, Email: input.Email, Password: string(hash)}

	if result := database.DB.Create(&user); result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cannot Create User",
		})
	}

	return c.JSON(fiber.Map{
		"user":    user,
		"message": "Created User",
	})
}

func Login(c *fiber.Ctx) error {
	var input dto.LoginDRO
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot Parse JSON",
		})
	}

	if errors := utils.ValidateStruct(input); errors != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"errors": errors,
		})
	}

	var user models.User

	database.DB.Where(&models.User{Email: input.Email}).First(&user)

	if user.ID == 0 {
		return c.JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return c.JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}
	secret := viper.GetString("JWT_SECRET")
	token, err := utils.GenerateJWTToken(user.ID, secret)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to login",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Successfully Logined",
		"token":   token,
		"user_id": user.ID,
	})
}
