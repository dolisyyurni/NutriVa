package main

import (
    "log"

    "github.com/joho/godotenv"

    "backend/config"
)

func main() {
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Failed to load .env")
    }

    db, err := config.ConnectDB()
    if err != nil {
        log.Fatal("Database connection failed:", err)
    }

    defer db.Close()

    log.Println("NutriVa database connected!")
}