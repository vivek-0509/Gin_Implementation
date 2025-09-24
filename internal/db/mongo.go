package db

import (
	"GO_Gin_Project/internal/config"
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoClient struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// Connect initializes new mongoDb client using the config provided
func Connect(cfg config.AppConfig) (*MongoClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, err
	}

	// verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB!")

	return &MongoClient{
		Client:   client,
		Database: client.Database(cfg.MongoDBName),
	}, nil
}

// Collection returns a handle to any collection dynamically
func (m *MongoClient) Collection(name string) *mongo.Collection {
	return m.Database.Collection(name)
}

// Disconnect closes the mongoDB connection
func (m *MongoClient) Disconnect(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
