package main

import (
    "log"

    "github.com/joho/godotenv"

    "github.com/dolisyyurni/backend/config"
)

func main() {
    err := godotenv.Load("../.env")
    if err != nil {
        log.Fatal("Failed to load .env: %v", err)
    }

    db, err := config.ConnectDB()
    if err != nil {
        log.Fatal("Database connection failed:", err)
    }

    defer db.Close()

    log.Println("NutriVa database connected!")
}