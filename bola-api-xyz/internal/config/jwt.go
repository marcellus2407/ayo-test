package config

import (
	"log"
	"os"
)

var JWTSecret []byte

func LoadJWTConfig() {
	JWTSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(JWTSecret) == 0 {
		log.Fatal("JWT_SECRET is required")
	}
}
