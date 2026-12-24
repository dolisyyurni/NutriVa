package routes

import (
    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/dolisyyurni/backend/internal/handlers"
    "github.com/dolisyyurni/backend/internal/middleware"
)

func SetupRoutes(
    router *gin.Engine,
    db *pgxpool.Pool,
) {
    auth := handlers.NewAuthHandler(db)

    api := router.Group("/api")
    {
        // Public authentication
        authRoutes := api.Group("/auth")
        {
            authRoutes.POST("/register", auth.Register)
            authRoutes.POST("/login", auth.Login)
            authRoutes.POST("/logout", auth.Logout)

            authRoutes.GET("/google", auth.GoogleLogin)
            authRoutes.GET("/google/callback", auth.GoogleCallback)
        }

        // Protected routes
        protected := api.Group("/")
        protected.Use(middleware.AuthRequired())
        {
            protected.GET("/auth/me", auth.Me)

            // Admin only
            admin := protected.Group("/admin")
            admin.Use(middleware.RequireRole("admin"))
            {
                admin.GET("/dashboard", func(c *gin.Context) {
                    c.JSON(200, gin.H{
                        "message": "Welcome Admin",
                    })
                })
            }

            // Nutritionist only
            nutritionist := protected.Group("/nutritionist")
            nutritionist.Use(
                middleware.RequireRole("nutritionist"),
            )
            {
                nutritionist.GET("/dashboard", func(c *gin.Context) {
                    c.JSON(200, gin.H{
                        "message": "Welcome Nutritionist",
                    })
                })
            }
        }
    }
}