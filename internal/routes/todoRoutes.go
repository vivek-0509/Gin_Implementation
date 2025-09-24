package routes

import (
	"GO_Gin_Project/internal/handlers"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, todoHandler *handlers.TodoHandler) {
	api := r.Group("/api")
	{
		t := api.Group("/todos")
		{
			t.POST("/", todoHandler.CreateTodo)
			t.GET("/", todoHandler.ListTodos)
			t.GET("/:id", todoHandler.GetTodo)
			t.PATCH("/:id", todoHandler.UpdateTodo)
			t.DELETE("/:id", todoHandler.DeleteTodo)
		}
	}
}
