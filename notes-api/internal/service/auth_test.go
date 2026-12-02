package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
)

const testSecret = "test-secret-that-is-at-least-32-chars"

// fakeUsers is an in-memory UserRepository for tests.
type fakeUsers struct {
	byEmail map[string]model.User
	nextID  uint
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byEmail: map[string]model.User{}, nextID: 1}
}

func (f *fakeUsers) Create(ctx context.Context, u model.User) (model.User, error) {
	if _, ok := f.byEmail[u.Email]; ok {
		return model.User{}, ErrEmailTaken
	}
	u.ID = f.nextID
	f.nextID++
	f.byEmail[u.Email] = u
	return u, nil
}

func (f *fakeUsers) GetByEmail(ctx context.Context, email string) (model.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return model.User{}, ErrNotFound
	}
	return u, nil
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name     string
		existing string // email registered before the call, if any
		email    string
		wantErr  error
	}{
		{name: "success", email: "ana@example.com"},
		{name: "duplicate email", existing: "ana@example.com", email: "ana@example.com", wantErr: ErrEmailTaken},
		{name: "duplicate email, different case", existing: "ana@example.com", email: " ANA@example.com", wantErr: ErrEmailTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			svc := NewAuthService(newFakeUsers(), testSecret)
			if tt.existing != "" {
				if _, err := svc.Register(ctx, tt.existing, "password123"); err != nil {
					t.Fatalf("setup register: %v", err)
				}
			}

			u, err := svc.Register(ctx, tt.email, "password123")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Register() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if u.Role != "user" {
				t.Errorf("Role = %q, want user", u.Role)
			}
			if !strings.HasPrefix(u.PasswordHash, "$2a$12$") {
				t.Errorf("PasswordHash = %q, want a bcrypt cost-12 hash", u.PasswordHash)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{name: "success", email: "ana@example.com", password: "password123"},
		{name: "wrong password", email: "ana@example.com", password: "wrong-password", wantErr: ErrInvalidCredentials},
		{name: "unknown email", email: "bob@example.com", password: "password123", wantErr: ErrInvalidCredentials},
	}

	ctx := context.Background()
	svc := NewAuthService(newFakeUsers(), testSecret)
	registered, err := svc.Register(ctx, "ana@example.com", "password123")
	if err != nil {
		t.Fatalf("setup register: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := svc.Login(ctx, tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Login() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}

			var claims Claims
			_, err = jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
				return []byte(testSecret), nil
			}, jwt.WithValidMethods([]string{"HS256"}))
			if err != nil {
				t.Fatalf("parse token: %v", err)
			}
			if claims.Subject != "1" || registered.ID != 1 {
				t.Errorf("sub = %q, want 1", claims.Subject)
			}
			if claims.Role != "user" {
				t.Errorf("role = %q, want user", claims.Role)
			}
			if got := claims.ExpiresAt.Sub(claims.IssuedAt.Time); got != AccessTokenTTL {
				t.Errorf("exp - iat = %v, want %v", got, AccessTokenTTL)
			}
		})
	}
}
