package repositories

import (
	"context"
	"errors"

	"github.com/dolisyyurni/backend/internal/models"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DB *pgxpool.Pool
}

func (r *UserRepository) Create(ctx context.Context, fullName, email, passwordHash string) (*models.User, error) {
	const query = `
		INSERT INTO users (full_name, email, password_hash, role, is_active)
		VALUES ($1, $2, $3, 'patient', TRUE)
		RETURNING id, full_name, email, password_hash, role, phone, is_active, created_at, updated_at
	`
	var user models.User
	err := r.DB.QueryRow(ctx, query, fullName, email, passwordHash).Scan(
		&user.ID, &user.FullName, &user.Email, &user.PasswordHash, &user.Role,
		&user.Phone, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errors.New("email already registered")
		}
		return nil, err
	}
	return &user, nil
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
