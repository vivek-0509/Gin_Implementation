package service

import (
	"GO_Gin_Project/internal/models"
	"GO_Gin_Project/internal/repositories"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TodoService struct {
	repo *repositories.TodoRepository
}

func NewTodoService(repo *repositories.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (svc *TodoService) Create(input models.CreateTodoInput) (*models.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return svc.repo.Create(ctx, input)
}

func (svc *TodoService) GetByID(id primitive.ObjectID) (*models.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return svc.repo.GetByID(ctx, id)
}

func (svc *TodoService) List(skip, limit int64, completed *bool, search string) ([]models.Todo, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return svc.repo.List(ctx, skip, limit, completed, search)
}

func (svc *TodoService) UpdateByID(id primitive.ObjectID, input models.UpdateTodoInput) (*models.Todo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return svc.repo.UpdateByID(ctx, id, input)
}

func (svc *TodoService) Delete(id primitive.ObjectID) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return svc.repo.DeleteByID(ctx, id)
}
