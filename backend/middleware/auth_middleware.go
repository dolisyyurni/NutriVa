package middleware

import (
    "net/http"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "github.com/dolisyyurni/backend/internal/handlers"
)

func AuthRequired() gin.HandlerFunc {
    return func(c *gin.Context) {
        tokenString, err := c.Cookie("nutriva_token")

        if err != nil || tokenString == "" {
            c.AbortWithStatusJSON(
                http.StatusUnauthorized,
                gin.H{"message": "Authentication required"},
            )
            return
        }

        claims := &handlers.Claims{}

        token, err := jwt.ParseWithClaims(
            tokenString,
            claims,
            func(token *jwt.Token) (interface{}, error) {
                if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
                    return nil, jwt.ErrSignatureInvalid
                }

                return []byte(os.Getenv("JWT_SECRET")), nil
            },
            jwt.WithIssuer("nutriva-api"),
        )

        if err != nil || !token.Valid {
            c.AbortWithStatusJSON(
                http.StatusUnauthorized,
                gin.H{"message": "Invalid or expired token"},
            )
            return
        }

        c.Set("user_id", claims.Subject)
        c.Set("user_role", claims.Role)

        c.Next()
    }
}

func RequireRole(roles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        role, exists := c.Get("user_role")

        if !exists {
            c.AbortWithStatusJSON(
                http.StatusUnauthorized,
                gin.H{"message": "Unauthorized"},
            )
            return
        }

        allowed := false

        for _, allowedRole := range roles {
            if strings.EqualFold(
                role.(string),
                allowedRole,
            ) {
                allowed = true
                break
            }
        }

        if !allowed {
            c.AbortWithStatusJSON(
                http.StatusForbidden,
                gin.H{"message": "Access denied"},
            )
            return
        }

        c.Next()
    }
}