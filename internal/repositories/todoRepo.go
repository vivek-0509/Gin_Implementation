package repositories

import (
	"GO_Gin_Project/internal/models"
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TodoRepository struct {
	collection *mongo.Collection
}

func NewTodoRepository(collection *mongo.Collection) *TodoRepository {
	return &TodoRepository{collection: collection}
}

func (repo *TodoRepository) Create(ctx context.Context, input models.CreateTodoInput) (*models.Todo, error) {
	now := time.Now().UTC()
	newTodo := models.Todo{
		ID:          primitive.NewObjectID(),
		Title:       input.Title,
		Completed:   false,
		Description: input.Description,
		Updated:     now,
		CreatedAt:   now,
	}

	_, err := repo.collection.InsertOne(ctx, newTodo)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return &newTodo, nil
}

func (repo *TodoRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Todo, error) {
	var todo models.Todo
	err := repo.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&todo)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (repo *TodoRepository) List(ctx context.Context, skip, limit int64, completed *bool, search string) ([]models.Todo, int64, error) {
	filter := bson.M{}
	if completed != nil {
		filter["completed"] = *completed
	}
	if search != "" {
		filter["title"] = bson.M{"$regex": search, "$options": "i"}
	}

	findOpts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := repo.collection.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var todos []models.Todo
	for cursor.Next(ctx) {
		var t models.Todo
		if err := cursor.Decode(&t); err != nil {
			return nil, 0, err
		}
		todos = append(todos, t)
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}

	total, err := repo.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return todos, total, nil
}

func (repo *TodoRepository) UpdateByID(ctx context.Context, id primitive.ObjectID, input models.UpdateTodoInput) (*models.Todo, error) {
	update := bson.M{"$set": bson.M{"updated_at": time.Now().UTC()}}
	set := update["$set"].(bson.M)
	if input.Title != nil {
		set["title"] = *input.Title
	}
	if input.Description != nil {
		set["description"] = *input.Description
	}
	if input.Completed != nil {
		set["completed"] = *input.Completed
	}

	res := repo.collection.FindOneAndUpdate(ctx, bson.M{"_id": id}, update, options.FindOneAndUpdate().SetReturnDocument(options.After))
	var updated models.Todo
	err := res.Decode(&updated)
	if err != nil {
		return nil, err
	}

	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (repo *TodoRepository) DeleteByID(ctx context.Context, id primitive.ObjectID) (bool, error) {
	res, err := repo.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}
