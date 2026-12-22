package bootstrap

import (
	"log"

	"alirezaaminii.github.io/link-shortener/config"
	"alirezaaminii.github.io/link-shortener/database"
	authRuuter "alirezaaminii.github.io/link-shortener/modules/auth/routes"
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

	app := fiber.New()
	authRuuter.RegisterRoute(app)

	log.Fatal(app.Listen(":" + cfg.PORT))
}
