package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.DELETE("/tasks", deleteTasks)

	server.POST("/tasks", createTask)
	server.GET("/tasks", getTasks) // filter needs to be added
	server.GET("/tasks/:id", getTask)
	server.PUT("/tasks/:id", updateTask)
	server.DELETE("/tasks/:id", deleteTask)
}
