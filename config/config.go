package config

import (
	"os"
	"time"
)

type Config struct {
	AppName   string
	Port      string
	DBDSN     string
	JWTSecret string
	JWTTTL    time.Duration
}

func LoadConfig() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	appName := os.Getenv("APP_NAME")
	if appName == "" {
		appName = "Insurance Claims API"
	}

	jwtTTL := 24 * time.Hour
	if raw := os.Getenv("JWT_TTL"); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			jwtTTL = d
		}
	}

	return Config{
		AppName:   appName,
		Port:      port,
		DBDSN:     os.Getenv("DB_DSN"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		JWTTTL:    jwtTTL,
	}
}
