package main

import (
    "log"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"

    "github.com/dolisyyurni/backend/config"
    "github.com/dolisyyurni/backend/internal/handlers"
)

func main() {
    // Load environment variables
    if err := godotenv.Load("../.env"); err != nil {
        log.Fatal("Failed to load .env:", err)
    }

    // Connect database
    db, err := config.ConnectDB()
    if err != nil {
        log.Fatal("Database connection failed:", err)
    }
    defer db.Close()

    log.Println("NutriVa database connected!")

    // Initialize Gin
    router := gin.Default()

    // Register routes
    router.GET("/api/health", handlers.HealthCheck)

    // Start HTTP server
    log.Println("NutriVa API running on http://localhost:8080")

    if err := router.Run(":8080"); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}