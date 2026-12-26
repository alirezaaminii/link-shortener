package routes

import (
	"alirezaaminii.github.io/link-shortener/internal/middleware"
	"alirezaaminii.github.io/link-shortener/modules/link/handler"
	"github.com/gofiber/fiber/v2"
)

func LinkRoute(router fiber.Router) {
	linkGroup := router.Group("/link")

	linkGroup.Post("/", middleware.AuthenticationMiddleware, handler.CreateLink)
	linkGroup.Delete("/:id", middleware.AuthenticationMiddleware, handler.DeleteLink)
	linkGroup.Get("/", middleware.AuthenticationMiddleware, handler.GetAllLinks)
	router.Get("/:code", handler.RedirectToLink)
}
