package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// task

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

var tasks = []Task{
	{ID: "1", Title: "Task 1", Description: "Description for Task 1", Completed: false},
	{ID: "2", Title: "Task 2", Description: "Description for Task 2", Completed: true},
	{ID: "3", Title: "Task 3", Description: "Description for Task 3", Completed: false},
}

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// get all tasks
	r.GET("/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, tasks)
	})

	// remove a task by ID
	r.DELETE("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")

		for i, task := range tasks {
			if task.ID == id {
				tasks = append(tasks[:i], tasks[i+1:]...)
				c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
	})

	// add a new task
	r.POST("/tasks", func(c *gin.Context) {
		var task Task
		if err := c.ShouldBindJSON(&task); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		task.ID = fmt.Sprintf("%d", len(tasks)+1)
		tasks = append(tasks, task)
		c.JSON(http.StatusCreated, task)
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
