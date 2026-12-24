package models

import "time"

type User struct {
    ID           string    `json:"id"`
    FullName     string    `json:"full_name"`
    Email        string    `json:"email"`
    PasswordHash string    `json:"-"`
    GoogleSub    *string   `json:"-"`
    Role         string    `json:"role"`
    Phone        *string   `json:"phone,omitempty"`
    IsActive     bool      `json:"is_active"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type RegisterRequest struct {
    FullName string `json:"full_name" binding:"required"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=10"`
    Phone    string `json:"phone"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}