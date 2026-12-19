package config

import "os"

type Config struct {
	AppName string
	Port    string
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

	return Config{
		AppName: appName,
		Port:    port,
	}
}
