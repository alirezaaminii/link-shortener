package errors

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
)

// Handler converts errors returned by Fiber handlers into JSON responses.
func Handler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal server error"

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code = fiberErr.Code
		message = fiberErr.Message
	} else {
		log.Printf("request failed: %v", err)
	}

	return c.Status(code).JSON(fiber.Map{"error": message})
}
