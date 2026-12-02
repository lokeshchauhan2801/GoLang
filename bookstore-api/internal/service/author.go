package service

import (
	"context"
	"errors"

	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
)

var ErrInvalidAuthor = errors.New("name is required")

// AuthorRepository is the storage the author service needs.
// Implementations return ErrNotFound for missing IDs.
type AuthorRepository interface {
	Create(ctx context.Context, a model.Author) (model.Author, error)
	Get(ctx context.Context, id uint) (model.Author, error)
}

type AuthorService struct {
	authors AuthorRepository
}

func NewAuthorService(authors AuthorRepository) *AuthorService {
	return &AuthorService{authors: authors}
}

func (s *AuthorService) Create(ctx context.Context, a model.Author) (model.Author, error) {
	if a.Name == "" {
		return model.Author{}, ErrInvalidAuthor
	}
	return s.authors.Create(ctx, a)
}

// Get returns the author together with their books.
func (s *AuthorService) Get(ctx context.Context, id uint) (model.Author, error) {
	return s.authors.Get(ctx, id)
}
