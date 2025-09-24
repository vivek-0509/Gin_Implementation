package handlers

import (
	"GO_Gin_Project/internal/models"
	"GO_Gin_Project/internal/service"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"strconv"
	"time"
)

type TodoHandler struct {
	svc *service.TodoService
}

func NewTodoHandler(svc *service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var input models.CreateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	todo, err := h.svc.Create(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "could not create todo"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": todo})
}

func (h *TodoHandler) GetTodo(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid id"})
		return
	}

	todo, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "could not fetch todo"})
		return
	}
	if todo == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "todo not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": todo})
}

func (h *TodoHandler) ListTodos(c *gin.Context) {
	skip := parseInt64Query(c, "skip", 0)
	limit := parseInt64Query(c, "limit", 20)
	completed := parseBoolPtr(c.Query("completed"))
	search := c.Query("search")

	todos, total, err := h.svc.List(skip, limit, completed, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to list todos"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"items": todos,
			"total": total,
			"skip":  skip,
			"limit": limit,
		},
	})
}

func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid id"})
		return
	}

	var input models.UpdateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	updated, err := h.svc.UpdateByID(id, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to update todo"})
		return
	}
	if updated == nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "todo not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": updated})
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid id"})
		return
	}

	deleted, err := h.svc.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to delete todo"})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "todo not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    gin.H{"deleted": true, "timestamp": time.Now().UTC()},
	})
}

// --- Helpers (could be moved to utils)
func parseInt64Query(c *gin.Context, key string, fallback int64) int64 {
	v := c.Query(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func parseBoolPtr(v string) *bool {
	if v == "" {
		return nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return nil
	}
	return &b
}
