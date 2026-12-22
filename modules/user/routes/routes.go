package routes

import (
	"alirezaaminii.github.io/link-shortener/internal/middleware"
	"alirezaaminii.github.io/link-shortener/modules/user/handler"
	"github.com/gofiber/fiber/v2"
)

func UserRoute(router fiber.Router) {
	authGroup := router.Group("/user")

	authGroup.Get("/profile", middleware.AuthenticationMiddleware, handler.GetProfile)
	authGroup.Patch("/profile", middleware.AuthenticationMiddleware, handler.UpdateProfile)
}
