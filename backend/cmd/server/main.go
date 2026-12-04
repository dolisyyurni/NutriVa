package main

import (
	"log"
	"os"

	"github.com/dolisyyurni/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/dolisyyurni/backend/config"
	"github.com/dolisyyurni/backend/internal/handlers"
	"github.com/dolisyyurni/backend/internal/repositories"
	"github.com/dolisyyurni/backend/internal/routes"
)

func main() {
	// Load from the repository root or backend directory; deployed environments can inject variables directly.
	_ = godotenv.Load(".env", "../.env")
	tokenSecret := os.Getenv("JWT_SECRET")
	if len(tokenSecret) < 32 {
		log.Fatal("JWT_SECRET must be set to at least 32 characters")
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

	// 4. Initialize Gin, auth services, and routes
	router := gin.Default()
	if origin := envOr("FRONTEND_ORIGIN", "http://localhost:5173"); origin != "" {
		router.Use(func(c *gin.Context) {
			if c.GetHeader("Origin") == origin {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
				c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
				c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			}
			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}
			c.Next()
		})
	}
	authHandler := handlers.NewAuthHandler(services.NewAuthService(userRepository, tokenSecret))

	// 5. Register routes
	routes.Register(router, authHandler)

	// 6. Start HTTP server
	log.Println("NutriVa API running on http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
