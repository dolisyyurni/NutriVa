package models

import "time"

type User struct {
    ID           string    `json:"id"`
    FullName     string    `json:"full_name"`
    Email        string    `json:"email"`
    PasswordHash string    `json:"-"`
    Role         string    `json:"role"`
    Phone        *string   `json:"phone,omitempty"`
    IsActive     bool      `json:"is_active"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}