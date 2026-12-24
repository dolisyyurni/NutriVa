package handlers

import (
    "context"
    "crypto/rand"
    "encoding/hex"
    "encoding/json"
    "errors"
    "net/http"
    "os"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/jackc/pgx/v5/pgxpool"
    "golang.org/x/crypto/bcrypt"
    "golang.org/x/oauth2"
    "golang.org/x/oauth2/google"
)

type AuthHandler struct {
    DB    *pgxpool.Pool
    OAuth *oauth2.Config
}

type Claims struct {
    Role string `json:"role"`
    jwt.RegisteredClaims
}

func NewAuthHandler(db *pgxpool.Pool) *AuthHandler {
    return &AuthHandler{
        DB: db,
        OAuth: &oauth2.Config{
            ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
            ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
            RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
            Scopes: []string{
                "openid",
                "email",
                "profile",
            },
            Endpoint: google.Endpoint,
        },
    }
}

func cookieSecure() bool {
    return os.Getenv("COOKIE_SECURE") == "true"
}

func (h *AuthHandler) setTokenCookie(
    c *gin.Context,
    token string,
) {
    c.SetCookie(
        "nutriva_token",
        token,
        3600,
        "/",
        "",
        cookieSecure(),
        true,
    )
}

func (h *AuthHandler) clearTokenCookie(c *gin.Context) {
    c.SetCookie(
        "nutriva_token",
        "",
        -1,
        "/",
        "",
        cookieSecure(),
        true,
    )
}

func (h *AuthHandler) generateJWT(
    id, email, role string,
) (string, error) {
    claims := Claims{
        Role: role,
        RegisteredClaims: jwt.RegisteredClaims{
            Subject:   id,
            Issuer:    "nutriva-api",
            ExpiresAt: jwt.NewNumericDate(
                time.Now().Add(1 * time.Hour),
            ),
            IssuedAt: jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(
        jwt.SigningMethodHS256,
        claims,
    )

    return token.SignedString(
        []byte(os.Getenv("JWT_SECRET")),
    )
}

// SIGN UP

func (h *AuthHandler) Register(c *gin.Context) {
    var req struct {
        FullName string `json:"full_name" binding:"required"`
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required,min=10"`
        Phone    string `json:"phone"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Data registrasi tidak valid",
        })
        return
    }

    req.Email = strings.ToLower(strings.TrimSpace(req.Email))
    req.FullName = strings.TrimSpace(req.FullName)

    if req.FullName == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Nama wajib diisi",
        })
        return
    }

    hashedPassword, err := bcrypt.GenerateFromPassword(
        []byte(req.Password),
        bcrypt.DefaultCost,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal memproses password",
        })
        return
    }

    _, err = h.DB.Exec(
        c.Request.Context(),
        `
        INSERT INTO users (
            id, full_name, email, password_hash,
            role, phone, is_active,
            created_at, updated_at
        )
        VALUES (
            $1, $2, $3, $4,
            'nutritionist', $5, false,
            NOW(), NOW()
        )
        `,
        uuid.NewString(),
        req.FullName,
        req.Email,
        string(hashedPassword),
        req.Phone,
    )

    if err != nil {
        var pgErr *pgconn.PgError

        if errors.As(err, &pgErr) &&
            pgErr.Code == "23505" {
            c.JSON(http.StatusConflict, gin.H{
                "message": "Email sudah terdaftar",
            })
            return
        }

        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal membuat akun",
        })
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "Registrasi berhasil. Akun menunggu persetujuan admin.",
    })
}

// SIGN IN

func (h *AuthHandler) Login(c *gin.Context) {
    var req struct {
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Email atau password tidak valid",
        })
        return
    }

    req.Email = strings.ToLower(strings.TrimSpace(req.Email))

    var (
        id           string
        fullName     string
        email        string
        passwordHash string
        role         string
        isActive     bool
    )

    err := h.DB.QueryRow(
        c.Request.Context(),
        `
        SELECT id, full_name, email,
               password_hash, role, is_active
        FROM users
        WHERE LOWER(email) = LOWER($1)
        `,
        req.Email,
    ).Scan(
        &id,
        &fullName,
        &email,
        &passwordHash,
        &role,
        &isActive,
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Email atau password salah",
        })
        return
    }

    err = bcrypt.CompareHashAndPassword(
        []byte(passwordHash),
        []byte(req.Password),
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Email atau password salah",
        })
        return
    }

    if !isActive {
        c.JSON(http.StatusForbidden, gin.H{
            "message": "Akun belum diaktifkan oleh admin",
        })
        return
    }

    token, err := h.generateJWT(id, email, role)

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "message": "Gagal membuat token",
        })
        return
    }

    h.setTokenCookie(c, token)

    c.JSON(http.StatusOK, gin.H{
        "message": "Login berhasil",
        "user": gin.H{
            "id":        id,
            "full_name": fullName,
            "email":     email,
            "role":      role,
        },
    })
}

// LOGOUT

func (h *AuthHandler) Logout(c *gin.Context) {
    h.clearTokenCookie(c)

    c.JSON(http.StatusOK, gin.H{
        "message": "Logout berhasil",
    })
}

// CURRENT USER

func (h *AuthHandler) Me(c *gin.Context) {
    userID, _ := c.Get("user_id")

    var (
        id        string
        fullName  string
        email     string
        role      string
        isActive  bool
    )

    err := h.DB.QueryRow(
        c.Request.Context(),
        `
        SELECT id, full_name, email, role, is_active
        FROM users
        WHERE id = $1
        `,
        userID,
    ).Scan(
        &id,
        &fullName,
        &email,
        &role,
        &isActive,
    )

    if err != nil || !isActive {
        h.clearTokenCookie(c)
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Sesi tidak valid",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "user": gin.H{
            "id":        id,
            "full_name": fullName,
            "email":     email,
            "role":      role,
        },
    })
}

