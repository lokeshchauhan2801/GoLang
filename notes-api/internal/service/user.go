package service

import (
	"context"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
)

type UserService struct {
	users UserRepository
}

func NewUserService(users UserRepository) *UserService {
	return &UserService{users: users}
}

// Me returns the caller's own account.
func (s *UserService) Me(ctx context.Context, actor Actor) (model.User, error) {
	return s.users.GetByID(ctx, actor.UserID)
}

// List returns every user. Only admins reach it (RequireRole("admin")).
func (s *UserService) List(ctx context.Context) ([]model.User, error) {
	return s.users.List(ctx)
}
