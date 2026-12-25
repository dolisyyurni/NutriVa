package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dolisyyurni/backend/internal/models"
	"github.com/dolisyyurni/backend/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("incorrect email or password")
var ErrEmailTaken = errors.New("email already registered")

type AuthService struct {
	users    *repositories.UserRepository
	tokenKey []byte
}

func NewAuthService(users *repositories.UserRepository, tokenSecret string) *AuthService {
	return &AuthService{users: users, tokenKey: []byte(tokenSecret)}
}

func (s *AuthService) Register(
    ctx context.Context,
    fullName, email, password string,
) (*models.User, string, error) {

    email = NormalizeEmail(email)

    // Hash password
    passwordHash, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )
    if err != nil {
        return nil, "", fmt.Errorf("hash password: %w", err)
    }

    err = s.users.Create(
        ctx,
        fullName,
        email,
        string(passwordHash),
        "",
    )
    if err != nil {
        return nil, "", err
    }

    user, err := s.users.FindByEmail(ctx, email)
    if err != nil {
        return nil, "", fmt.Errorf("find created user: %w", err)
    }

    return user, "", nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil || !user.IsActive || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, "", ErrInvalidCredentials
	}
	token, err := s.issueToken(user)
	return user, token, err
}

func (s *AuthService) issueToken(user *models.User) (string, error) {
	encode := base64.RawURLEncoding.EncodeToString
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{"sub": user.ID, "email": user.Email, "role": user.Role, "exp": time.Now().Add(24 * time.Hour).Unix()})
	if err != nil {
		return "", err
	}
	unsigned := encode(header) + "." + encode(claims)
	mac := hmac.New(sha256.New, s.tokenKey)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + encode(mac.Sum(nil)), nil
}

func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
