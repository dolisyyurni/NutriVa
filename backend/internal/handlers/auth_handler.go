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

// GOOGLE LOGIN - START

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
    stateBytes := make([]byte, 32)

    if _, err := rand.Read(stateBytes); err != nil {
        c.JSON(500, gin.H{"message": "OAuth initialization failed"})
        return
    }

    state := hex.EncodeToString(stateBytes)

    c.SetCookie(
        "oauth_state",
        state,
        600,
        "/",
        "",
        cookieSecure(),
        true,
    )

    url := h.OAuth.AuthCodeURL(
        state,
        oauth2.AccessTypeOnline,
    )

    c.Redirect(http.StatusTemporaryRedirect, url)
}

// GOOGLE LOGIN - CALLBACK

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
    stateCookie, err := c.Cookie("oauth_state")

    h.clearOAuthState(c)

    if err != nil ||
        stateCookie == "" ||
        stateCookie != c.Query("state") {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid OAuth state",
        })
        return
    }

    code := c.Query("code")

    if code == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": "Google authorization failed",
        })
        return
    }

    token, err := h.OAuth.Exchange(
        c.Request.Context(),
        code,
    )

    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Google authentication failed",
        })
        return
    }

    client := h.OAuth.Client(
        c.Request.Context(),
        token,
    )

    response, err := client.Get(
        "https://www.googleapis.com/oauth2/v3/userinfo",
    )

    if err != nil {
        c.JSON(500, gin.H{"message": "Failed to retrieve Google profile"})
        return
    }
    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Invalid Google profile",
        })
        return
    }

    var googleUser struct {
        Sub           string `json:"sub"`
        Email         string `json:"email"`
        Name          string `json:"name"`
        EmailVerified bool   `json:"email_verified"`
    }

    if err := json.NewDecoder(response.Body).Decode(&googleUser); err != nil {
        c.JSON(500, gin.H{"message": "Invalid Google response"})
        return
    }

    if googleUser.Sub == "" ||
        googleUser.Email == "" ||
        !googleUser.EmailVerified {
        c.JSON(http.StatusUnauthorized, gin.H{
            "message": "Google email is not verified",
        })
        return
    }

    googleUser.Email = strings.ToLower(
        strings.TrimSpace(googleUser.Email),
    )

    var (
        id       string
        email    string
        role     string
        active   bool
    )

    // 1. Cari berdasarkan Google ID.
    err = h.DB.QueryRow(
        c.Request.Context(),
        `
        SELECT id, email, role, is_active
        FROM users
        WHERE google_sub = $1
        `,
        googleUser.Sub,
    ).Scan(&id, &email, &role, &active)

    if errors.Is(err, pgx.ErrNoRows) {
        // 2. Cari berdasarkan email.
        err = h.DB.QueryRow(
            c.Request.Context(),
            `
            SELECT id, email, role, is_active
            FROM users
            WHERE LOWER(email) = LOWER($1)
            `,
            googleUser.Email,
        ).Scan(&id, &email, &role, &active)

        if errors.Is(err, pgx.ErrNoRows) {
            // 3. Akun baru dibuat sebagai pending.
            randomPassword := make([]byte, 32)

            if _, err := rand.Read(randomPassword); err != nil {
                c.JSON(500, gin.H{"message": "Account creation failed"})
                return
            }

            passwordHash, err := bcrypt.GenerateFromPassword(
                randomPassword,
                bcrypt.DefaultCost,
            )

            if err != nil {
                c.JSON(500, gin.H{"message": "Account creation failed"})
                return
            }

            id = uuid.NewString()
            role = "nutritionist"
            active = false

            _, err = h.DB.Exec(
                c.Request.Context(),
                `
                INSERT INTO users (
                    id, full_name, email, password_hash,
                    google_sub, role, is_active,
                    created_at, updated_at
                )
                VALUES ($1, $2, $3, $4, $5,
                        'nutritionist', false, NOW(), NOW())
                `,
                id,
                googleUser.Name,
                googleUser.Email,
                string(passwordHash),
                googleUser.Sub,
            )

            if err != nil {
                c.JSON(500, gin.H{"message": "Account creation failed"})
                return
            }
        } else if err == nil {
            // 4. Hubungkan Google dengan akun lama.
            _, err = h.DB.Exec(
                c.Request.Context(),
                `
                UPDATE users
                SET google_sub = $1, updated_at = NOW()
                WHERE id = $2 AND google_sub IS NULL
                `,
                googleUser.Sub,
                id,
            )

            if err != nil {
                c.JSON(500, gin.H{"message": "Account linking failed"})
                return
            }
        }
    }

    if err != nil {
        c.JSON(500, gin.H{"message": "Account lookup failed"})
        return
    }

    if !active {
        c.Redirect(
            http.StatusTemporaryRedirect,
            os.Getenv("FRONTEND_URL")+"/login?status=pending",
        )
        return
    }

    jwtToken, err := h.generateJWT(id, email, role)

    if err != nil {
        c.JSON(500, gin.H{"message": "Token generation failed"})
        return
    }

    h.setTokenCookie(c, jwtToken)

    c.Redirect(
        http.StatusTemporaryRedirect,
        os.Getenv("FRONTEND_URL")+"/auth/callback",
    )
}

func (h *AuthHandler) clearOAuthState(c *gin.Context) {
    c.SetCookie(
        "oauth_state",
        "",
        -1,
        "/",
        "",
        cookieSecure(),
        true,
    )
}