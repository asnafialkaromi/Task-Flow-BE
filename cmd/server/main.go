package main

import (
	"taskflow/internal/config"
	"taskflow/internal/db"
	"taskflow/internal/module/auth"
	"taskflow/internal/module/task"
	"taskflow/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()

	db := db.Connect()
	db.AutoMigrate(&auth.User{}, &task.Task{})

	r := gin.Default()

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)

	taskRepo := task.NewRepository(db)
	taskService := task.NewService(taskRepo)
	taskHandler := task.NewHandler(taskService)

	router.Setup(r, authHandler, taskHandler)

	r.Run(":8080")
}
