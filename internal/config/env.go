package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
		panic(err)
	}
}

func DBPath() string {
	if v := os.Getenv("DBPATH"); v != "" {
		return v
	}
	return "bookhub.db"
}
