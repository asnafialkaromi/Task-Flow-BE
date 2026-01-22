package router

import (
	"taskflow/internal/middleware"
	"taskflow/internal/module/auth"
	"taskflow/internal/module/task"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, authH *auth.Handler, taskH *task.Handler) {
	api := r.Group("/api")

	api.POST("/register", authH.Register)
	api.POST("/login", authH.Login)

	protected := api.Group("/")
	protected.Use(middleware.Auth())

	protected.GET("/tasks", taskH.GetTasks)
	protected.POST("/tasks", taskH.CreateTask)
	protected.PUT("/tasks/:id", taskH.UpdateTask)
	protected.DELETE("/tasks/:id", taskH.DeleteTask)

}
