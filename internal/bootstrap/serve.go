package bootstrap

import (
	"log"

	"alirezaaminii.github.io/link-shortener/config"
	"alirezaaminii.github.io/link-shortener/database"
	"github.com/gofiber/fiber/v2"
)

func StartServer() {
	cfg, err := config.LoadConfig(".")

	if err != nil {
		log.Fatalf("env failed to load: %v", err, cfg)
	}

	log.Println("env loaded successfully")

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("database loaded successfully")
	_ = db

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Link shortener is running")
	})

	log.Fatal(app.Listen(":" + cfg.PORT))
}
