package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DiscordToken string
	TMDBAPIKey   string
	DatabaseURL  string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Println("WARNING: DATABASE_URL is not set. Please set DATABASE_URL in your .env file or environment.")
	}

	return &Config{
		DiscordToken: os.Getenv("DISCORD_TOKEN"),
		TMDBAPIKey:   os.Getenv("TMDB_API_KEY"),
		DatabaseURL:  dbURL,
	}
}