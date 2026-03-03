package routes

import (
	"net/http"
	"strconv"

	"example.com/taskmaster/models"
	"github.com/gin-gonic/gin"
)

func createTask(context *gin.Context) {
	var task models.Task
	err := context.ShouldBindJSON(&task)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error":   err.Error(),
		})
		return
	}
	err = task.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not create tasks. Try again later",
			"error":   err.Error(),
		})
		return
	}

	context.JSON(http.StatusCreated, gin.H{
		"message": "Task created",
		"task":    task,
	})
}

func getTasks(context *gin.Context) {
	status := context.Query("status")
	priority := context.Query("priority")
	dueDate := context.Query("dueDate")

	tasks, err := models.GetAllTasks(status, priority, dueDate)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message:": "Could not get all tasks. Try again later"})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "All tasks fetched",
		"tasks":   tasks,
	})
}

func deleteTasks(context *gin.Context) {
	err := models.DeleteAllTasks()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete all tasks. Try again later"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "All tasks deleted"})
}

func deleteTask(context *gin.Context) {
	taskID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse task ID"})
	}

	err = models.DeleteTaskByID(taskID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete task. Try again later"})
	}

	context.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

func updateTask(context *gin.Context) {
	var task models.Task
	err := context.ShouldBindJSON(&task)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse request data"})
		return
	}

	taskID := context.Param("id")
	err = task.UpdateTaskByID(taskID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update task. Try again later"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Task update successfully"})
}

func getTask(context *gin.Context) {
	taskID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse task ID"})
		return
	}

	task, err := models.GetTaskByID(taskID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get task. Try again later"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Task fetched successfully", "task": task})
}
