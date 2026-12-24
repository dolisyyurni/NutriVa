package main

import (
    "log"
    "os"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"

    "github.com/dolisyyurni/backend/config"
    "github.com/dolisyyurni/backend/internal/routes"
)

func main() {
    // Load root .env
    if err := godotenv.Load("../.env"); err != nil {
        log.Println("Using system environment variables")
    }

    if os.Getenv("JWT_SECRET") == "" {
        log.Fatal("JWT_SECRET is required")
    }

    db, err := config.ConnectDatabase()

    if err != nil {
        log.Fatal("Database connection failed:", err)
    }

    defer db.Close()

    log.Println("PostgreSQL connected successfully")

    router := gin.Default()

    router.Use(cors.New(cors.Config{
        AllowOrigins: []string{
            os.Getenv("FRONTEND_URL"),
        },
        AllowMethods: []string{
            "GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
        },
        AllowHeaders: []string{
            "Origin",
            "Content-Type",
            "Accept",
            "X-CSRF-Token",
        },
        AllowCredentials: true,
    }))

    router.GET("/api/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "NutriVa API running",
        })
    })

    routes.SetupRoutes(router, db)

    log.Println("NutriVa server running on :8080")

    if err := router.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}