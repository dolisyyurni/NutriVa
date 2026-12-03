package config

import (
    "context"
    "fmt"
    "os"

    "github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB() (*pgxpool.Pool, error) {
    connString := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s?sslmode=%s",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"),
        os.Getenv("DB_SSLMODE"),
    )

    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        return nil, err
    }

    db, err := pgxpool.NewWithConfig(
        context.Background(),
        config,
    )

    if err != nil {
        return nil, err
    }

    if err := db.Ping(context.Background()); err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}