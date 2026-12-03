
package config

import (
    "context"
    "fmt"
    "net"
    "net/url"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB() (*pgxpool.Pool, error) {
    // Read environment variables
    dbHost := os.Getenv("DB_HOST")
    dbPort := os.Getenv("DB_PORT")
    dbUser := os.Getenv("DB_USER")
    dbPassword := os.Getenv("DB_PASSWORD")
    dbName := os.Getenv("DB_NAME")
    dbSSLMode := os.Getenv("DB_SSLMODE")

    // Validate required variables
    if dbHost == "" || dbPort == "" ||
        dbUser == "" || dbPassword == "" ||
        dbName == "" {
        return nil, fmt.Errorf(
            "database environment variables are incomplete",
        )
    }

    if dbSSLMode == "" {
        dbSSLMode = "disable"
    }

    // Build connection URL safely
    connURL := url.URL{
        Scheme: "postgres",
        User: url.UserPassword(dbUser, dbPassword),
        Host: net.JoinHostPort(dbHost, dbPort),
        Path: dbName,
    }

    query := url.Values{}
    query.Set("sslmode", dbSSLMode)
    connURL.RawQuery = query.Encode()

    // Parse PostgreSQL configuration
    config, err := pgxpool.ParseConfig(connURL.String())
    if err != nil {
        return nil, fmt.Errorf(
            "failed to parse database config: %w", err,
        )
    }

    // Create connection pool
    ctx, cancel := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer cancel()

    db, err := pgxpool.NewWithConfig(ctx, config)
    if err != nil {
        return nil, fmt.Errorf(
            "failed to create database pool: %w", err,
        )
    }

    // Test connection
    if err := db.Ping(ctx); err != nil {
        db.Close()
        return nil, fmt.Errorf(
            "failed to ping database: %w", err,
        )
    }

    return db, nil
}
