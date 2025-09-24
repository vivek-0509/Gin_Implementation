package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Todo struct {
	ID          primitive.ObjectID `json:"_id" bson:"_id"`
	Title       string             `json:"title" bson:"title"`
	Completed   bool               `json:"completed" bson:"completed"`
	Description string             `json:"description" bson:"description"`
	Updated     time.Time          `json:"updated" bson:"updated"`
	CreatedAt   time.Time          `json:"created" bson:"created"`
}

type CreateTodoInput struct {
	Title       string `json:"title" bson:"title" binding:"required,min=1,max=200"`
	Description string `json:"description" bson:"description" binding:"required,min=1,max=2000"`
}

type UpdateTodoInput struct {
	Title       *string `json:"title" bson:"title"`
	Description *bool   `json:"description" bson:"description" binding:"omitempty,min=1,max=200"`
	Completed   *bool   `json:"completed" bson:"completed" binding:"omitempty,min=1,max=2000"`
}
