
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/dolisyyurni/backend/config"
	"github.com/dolisyyurni/backend/internal/handlers"
	"github.com/dolisyyurni/backend/internal/repositories"
)

func main() {
	// 1. Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Fatal("Failed to load .env:", err)
	}

	// 2. Connect to PostgreSQL
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	log.Println("NutriVa database connected!")

	// 3. Initialize repositories
	userRepository := repositories.NewUserRepository(db)

	// 4. Initialize Gin
	router := gin.Default()

	// 5. Register routes
	router.GET("/api/health", handlers.HealthCheck)

	// 6. Start HTTP server
	log.Println("NutriVa API running on http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}

	// Prevent unused variable error until Auth Service is implemented.
	_ = userRepository
}
