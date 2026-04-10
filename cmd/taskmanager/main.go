package main

import (
        "context"
    "log"
    "github.com/joho/godotenv"
    "github.com/gin-gonic/gin"

    "github.com/benmunyasya/taskmanager/internal/common"
    "github.com/benmunyasya/taskmanager/internal/tasks"
    "github.com/benmunyasya/taskmanager/internal/tasks/infrastructure"
    taskrest "github.com/benmunyasya/taskmanager/internal/tasks/inbound/rest"
    "github.com/benmunyasya/taskmanager/internal/jobs"

    "github.com/benmunyasya/taskmanager/internal/users"
    userinfra "github.com/benmunyasya/taskmanager/internal/users/infrastructure"
    userrest "github.com/benmunyasya/taskmanager/internal/users/inbound/rest"

    "github.com/benmunyasya/taskmanager/internal/auth"
)

func main() {
    // Load environment variables from .env file
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, relying on system environment")
    }

    // Connect to Postgres
    db := common.NewDB()
    defer db.Close()

    // Task repo + service + handler (Postgres-backed)
    taskRepo := infrastructure.NewPostgresRepo(db)
    taskService := tasks.NewService(taskRepo)
    taskHandler := taskrest.NewHandler(taskService)

    // User repo + service + handler
    userRepo := userinfra.NewPostgresUserRepo(db)
    userService := users.NewService(userRepo)
    userHandler := userrest.NewHandler(userService)

    // Gin router
    r := gin.Default()

    // Public routes (register, login)
    userHandler.RegisterRoutes(r)

    // Protected routes (tasks)
    authGroup := r.Group("/api")
    authGroup.Use(auth.AuthMiddleware())
    taskHandler.RegisterRoutes(authGroup)
     // --- Start background worker ---
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    worker := jobs.NewWorker(taskService)
    go worker.Start(ctx) // runs in its own goroutine

    // Start server
    r.Run(":8080")
}
