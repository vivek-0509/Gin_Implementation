package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port               string
	MongoURI           string
	MongoDBName        string
	TodoCollectionName string
}

// to load env and returns app config
func Load() AppConfig {
	_ = godotenv.Load()

	cfg := AppConfig{
		Port:               os.Getenv("PORT"),
		MongoURI:           os.Getenv("MONGO_URI"),
		MongoDBName:        os.Getenv("MONGO_DB_NAME"),
		TodoCollectionName: os.Getenv("MONGO_TODO_COLLECTION_NAME"),
	}

	if cfg.MongoURI == "" || cfg.MongoDBName == "" {
		log.Fatal("MONGO_URI and MONGO_DB_NAME are required")
	}

	return cfg

}
