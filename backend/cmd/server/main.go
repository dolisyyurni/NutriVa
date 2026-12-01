package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()

    router.GET("/api/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "NutriCare API is running",
        })
    })

    router.Run(":8080")
}