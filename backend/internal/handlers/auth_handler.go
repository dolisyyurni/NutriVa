package handlers

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/dolisyyurni/backend/internal/models"
	"github.com/dolisyyurni/backend/internal/services"
	"github.com/gin-gonic/gin"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type AuthHandler struct{ service *services.AuthService }

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

type authRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var request authRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid sign-up details."})
		return
	}
	request.FullName = strings.TrimSpace(request.FullName)
	request.Email = services.NormalizeEmail(request.Email)
	if request.FullName == "" || len([]rune(request.FullName)) > 120 || !emailPattern.MatchString(request.Email) || len(request.Password) < 8 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Enter a valid name and email, and a password of at least 8 characters."})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, token, err := h.service.Register(ctx, request.FullName, request.Email, request.Password)
	if err != nil {
		if strings.Contains(err.Error(), "email already registered") {
			c.JSON(http.StatusConflict, gin.H{"message": "This email is already registered. Please sign in."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Your account could not be created. Please try again."})
		return
	}
	c.JSON(http.StatusCreated, authResponse(user, token))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request authRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid sign-in details."})
		return
	}
	request.Email = services.NormalizeEmail(request.Email)
	if !emailPattern.MatchString(request.Email) || request.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Enter a valid email and password."})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	user, token, err := h.service.Login(ctx, request.Email, request.Password)
	if errors.Is(err, services.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Incorrect email or password."})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "You could not be signed in. Please try again."})
		return
	}
	c.JSON(http.StatusOK, authResponse(user, token))
}

func authResponse(user *models.User, token string) gin.H {
	return gin.H{"token": token, "token_type": "Bearer", "user": gin.H{"id": user.ID, "full_name": user.FullName, "email": user.Email, "role": user.Role}}
}
