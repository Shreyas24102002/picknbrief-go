package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GeminiURL string
	GeminiKey string
}

func Load() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	return &Config{
		GeminiURL: os.Getenv("GEMINI_API_URL"),
		GeminiKey: os.Getenv("GEMINI_API_KEY"),
	}
}
