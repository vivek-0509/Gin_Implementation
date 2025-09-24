package server

import (
	"GO_Gin_Project/internal/handlers"
	"GO_Gin_Project/internal/routes"
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter creates a Gin engine with default middleware, health endpoint, and API routes.
func NewRouter(todoHandler *handlers.TodoHandler) *gin.Engine {
	r := gin.Default()

	// Health endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	routes.Register(r, todoHandler)
	return r
}