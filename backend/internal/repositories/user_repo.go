package repositories

import (
    "context"
    "errors"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/dolisyyurni/backend/internal/models"
)

type UserRepository struct {
    DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
    return &UserRepository{DB: db}
}

func (r *UserRepository) FindByEmail(
    ctx context.Context,
    email string,
) (*models.User, error) {
    user := &models.User{}

    err := r.DB.QueryRow(ctx, `
        SELECT id, full_name, email,
               password_hash, role,
               is_active, created_at, updated_at
        FROM users
        WHERE LOWER(email) = LOWER($1)
    `, email).Scan(
        &user.ID,
        &user.FullName,
        &user.Email,
        &user.PasswordHash,
        &user.Role,
        &user.IsActive,
        &user.CreatedAt,
        &user.UpdatedAt,
    )

    if err != nil {
        return nil, err
    }

    return user, nil
}

func (r *UserRepository) FindByID(
    ctx context.Context,
    id string,
) (*models.User, error) {
    user := &models.User{}

    err := r.DB.QueryRow(ctx, `
        SELECT id, full_name, email,
               password_hash, role,
               is_active, created_at, updated_at
        FROM users
        WHERE id = $1
    `, id).Scan(
        &user.ID,
        &user.FullName,
        &user.Email,
        &user.PasswordHash,
        &user.Role,
        &user.IsActive,
        &user.CreatedAt,
        &user.UpdatedAt,
    )

    return user, err
}

func (r *UserRepository) Create(
    ctx context.Context,
    fullName, email, passwordHash, phone string,
) error {
    id := uuid.NewString()

    _, err := r.DB.Exec(ctx, `
        INSERT INTO users (
            id, full_name, email,
            password_hash, role,
            phone, is_active,
            created_at, updated_at
        )
        VALUES (
            $1, $2, $3, $4,
            'nutritionist', $5, false,
            NOW(), NOW()
        )
    `,
        id,
        fullName,
        email,
        passwordHash,
        phone,
    )

    return err
}

var ErrUserNotFound = errors.New("user not found")

func IsNotFound(err error) bool {
    return errors.Is(err, pgx.ErrNoRows)
}