package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Credentials struct {
	Email    string
	Password string
}

func LoadEnv() Credentials {
	godotenv.Load()

	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		log.Fatal("Email or password missing in .env")
	}

	return Credentials{
		Email:    email,
		Password: password,
	}
}