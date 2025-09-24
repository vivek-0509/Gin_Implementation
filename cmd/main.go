package main

import (
	"GO_Gin_Project/internal/config"
	"GO_Gin_Project/internal/db"
	"GO_Gin_Project/internal/handlers"
	"GO_Gin_Project/internal/repositories"
	"GO_Gin_Project/internal/server"
	"GO_Gin_Project/internal/service"
	"context"
	"log"
	"time"
)

func main() {

	cfg := config.Load()

	mongoClient, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
	}()

	todoColl := mongoClient.Collection(cfg.TodoCollectionName)
	todoRepo := repositories.NewTodoRepository(todoColl)
	todoService := service.NewTodoService(todoRepo)
	todoHandler := handlers.NewTodoHandler(todoService)

	r := server.NewRouter(todoHandler)

	addr := ":" + cfg.Port
	log.Printf("Listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
