package routes

import (
	"github.com/dolisyyurni/backend/internal/handlers"
	"github.com/gin-gonic/gin"
)

func Register(router *gin.Engine, auth *handlers.AuthHandler) {
	router.GET("/api/health", handlers.HealthCheck)
	router.POST("/api/auth/signup", auth.Register)
	router.POST("/api/auth/login", auth.Login)
}
