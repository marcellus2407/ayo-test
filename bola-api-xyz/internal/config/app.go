package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var AppPort string

func LoadAppConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system env")
	}

	AppPort = os.Getenv("APP_PORT")
	if AppPort == "" {
		AppPort = "8080"
	}
}
