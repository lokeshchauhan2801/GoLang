package service

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/pkg/response"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost     = 12
	defaultRole    = "user"
	AccessTokenTTL = 15 * time.Minute
)

var (
	ErrEmailTaken = &response.AppError{
		Status: http.StatusConflict, Code: "email_taken", Message: "email is already registered",
	}
	// ErrInvalidCredentials is returned for both an unknown email and a wrong
	// password, so callers cannot learn which emails have accounts.
	ErrInvalidCredentials = &response.AppError{
		Status: http.StatusUnauthorized, Code: "invalid_credentials", Message: "invalid email or password",
	}
)

// UserRepository is the storage the auth service needs. Create returns
// ErrEmailTaken for a duplicate email; GetByEmail returns ErrNotFound.
type UserRepository interface {
	Create(ctx context.Context, u model.User) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
}

// Claims are the JWT claims: sub (user ID), role, iat and exp.
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	users  UserRepository
	secret []byte
	now    func() time.Time
}

func NewAuthService(users UserRepository, secret string) *AuthService {
	return &AuthService{users: users, secret: []byte(secret), now: time.Now}
}

// Register creates a user with a bcrypt hash of the password.
func (s *AuthService) Register(ctx context.Context, email, password string) (model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return model.User{}, err
	}
	return s.users.Create(ctx, model.User{
		Email:        normalizeEmail(email),
		PasswordHash: string(hash),
		Role:         defaultRole,
	})
}

// Login checks the credentials and returns a signed HS256 access token.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.users.GetByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, ErrNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}

	now := s.now()
	claims := Claims{
		Role: u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(u.ID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
