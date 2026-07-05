package api

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/miuratouya/go-rest-api/internal/task"
)

type RouterDependencies struct {
	Logger      *slog.Logger
	TaskService task.Service
}

func NewRouter(dependencies RouterDependencies) *gin.Engine {
	handler := &Handler{
		taskService: dependencies.TaskService,
	}

	router := gin.New()
	router.Use(withRequestID())
	router.Use(withLogging(dependencies.Logger))
	router.Use(withRecover(dependencies.Logger))

	router.GET("/healthz", handler.healthz)
	router.GET("/tasks", handler.listTasks)
	router.GET("/tasks/:id", handler.getTask)
	router.POST("/tasks", handler.createTask)
	router.PATCH("/tasks/:id", handler.updateTask)
	router.DELETE("/tasks/:id", handler.deleteTask)

	return router
}
