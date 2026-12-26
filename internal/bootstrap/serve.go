package bootstrap

import (
	"log"

	"alirezaaminii.github.io/link-shortener/config"
	"alirezaaminii.github.io/link-shortener/database"
	appErrors "alirezaaminii.github.io/link-shortener/internal/errors"
	authRouter "alirezaaminii.github.io/link-shortener/modules/auth/routes"
	linkRouter "alirezaaminii.github.io/link-shortener/modules/link/routes"
	userRouter "alirezaaminii.github.io/link-shortener/modules/user/routes"
	"github.com/gofiber/fiber/v2"
)

func StartServer() {
	cfg, err := config.LoadConfig(".")

	if err != nil {
		log.Fatalf("env failed to load: %v", err)
	}

	log.Println("env loaded successfully")

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("database connected successfully")
	_ = db

	app := fiber.New(fiber.Config{ErrorHandler: appErrors.Handler})
	authRouter.RegisterRoute(app)
	userRouter.UserRoute(app)
	linkRouter.LinkRoute(app)

	log.Fatal(app.Listen(":" + cfg.PORT))
}
