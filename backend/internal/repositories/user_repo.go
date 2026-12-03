package repositories

import (
    "context"

    "github.com/dolisyyurni/backend/internal/models"
    "github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
    DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
    return &UserRepository{
        DB: db,
    }
}

func (r *UserRepository) FindByEmail(
    ctx context.Context,
    email string,
) (*models.User, error) {

    query := `
        SELECT
            id,
            full_name,
            email,
            password_hash,
            role,
            phone,
            is_active,
            created_at,
            updated_at
        FROM users
        WHERE email = $1
    `

    var user models.User

    err := r.DB.QueryRow(ctx, query, email).Scan(
        &user.ID,
        &user.FullName,
        &user.Email,
        &user.PasswordHash,
        &user.Role,
        &user.Phone,
        &user.IsActive,
        &user.CreatedAt,
        &user.UpdatedAt,
    )

    if err != nil {
        return nil, err
    }

    return &user, nil
}