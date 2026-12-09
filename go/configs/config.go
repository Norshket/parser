package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ParseSite string
	DB        DBConfig
}

type DBConfig struct {
	DSN string
}

func NewConfig() *Config {

	if err := godotenv.Load(); err != nil {
		log.Println("Erroro loading .env, using default config")
	}

	return &Config{
		ParseSite: os.Getenv("PARSE_SITE"),
		DB: DBConfig{
			DSN: os.Getenv("DSN"),
		},
	}
}
