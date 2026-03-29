// Package config loads and validates environment-based application settings.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	SecureCookies bool
}

// Load reads configuration from environment variables and validates required fields.
func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	if port[0] != ':' {
		port = ":" + port
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		host := os.Getenv("DB_HOST")
		user := os.Getenv("DB_USER")
		pass := os.Getenv("DB_PASSWORD")
		name := os.Getenv("DB_NAME")
		dbPort := os.Getenv("DB_PORT")
		if dbPort == "" {
			dbPort = "5432"
		}
		if host == "" || user == "" || pass == "" || name == "" {
			return nil, fmt.Errorf("DB_HOST, DB_USER, DB_PASSWORD, DB_NAME must be set")
		}
		dbURL = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			host, dbPort, user, pass, name)
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET must be set")
	}
	if len(secret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	secure := false
	if v := os.Getenv("ENV"); v == "production" {
		secure = true
	}
	if v, err := strconv.ParseBool(os.Getenv("SECURE_COOKIES")); err == nil {
		secure = v
	}

	return &Config{
		Port:          port,
		DatabaseURL:   dbURL,
		JWTSecret:     secret,
		SecureCookies: secure,
	}, nil
}
