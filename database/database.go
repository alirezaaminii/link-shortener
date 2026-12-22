package database

import (
	"fmt"
	"net"
	"net/url"

	"alirezaaminii.github.io/link-shortener/config"
	"alirezaaminii.github.io/link-shortener/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(cfg config.Config) (*gorm.DB, error) {
	dbURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   cfg.DBName,
	}

	query := dbURL.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	dbURL.RawQuery = query.Encode()

	db, err := gorm.Open(postgres.Open(dbURL.String()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	DB = db
	err = DB.AutoMigrate(&models.Link{}, &models.User{})
	if err != nil {
		return nil, err
	}

	return DB, nil
}
