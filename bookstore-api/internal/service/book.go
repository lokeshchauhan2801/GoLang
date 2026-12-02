package service

import (
	"context"
	"errors"

	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrInvalidBook = errors.New("title and author are required")
)

// BookRepository is the storage the service needs. It is declared here, where
// it is used, so the service depends on behaviour rather than a concrete store.
type BookRepository interface {
	List(ctx context.Context, author string) []model.Book
	Get(ctx context.Context, id int) (model.Book, bool)
	Create(ctx context.Context, b model.Book) model.Book
	Update(ctx context.Context, id int, b model.Book) (model.Book, bool)
	Delete(ctx context.Context, id int) bool
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) List(ctx context.Context, author string) []model.Book {
	return s.repo.List(ctx, author)
}

func (s *BookService) Get(ctx context.Context, id int) (model.Book, error) {
	b, ok := s.repo.Get(ctx, id)
	if !ok {
		return model.Book{}, ErrNotFound
	}
	return b, nil
}

func (s *BookService) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := validate(b); err != nil {
		return model.Book{}, err
	}
	return s.repo.Create(ctx, b), nil
}

func (s *BookService) Update(ctx context.Context, id int, b model.Book) (model.Book, error) {
	if err := validate(b); err != nil {
		return model.Book{}, err
	}
	updated, ok := s.repo.Update(ctx, id, b)
	if !ok {
		return model.Book{}, ErrNotFound
	}
	return updated, nil
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	if !s.repo.Delete(ctx, id) {
		return ErrNotFound
	}
	return nil
}

// validate holds the book rules: a book needs a title and an author.
func validate(b model.Book) error {
	if b.Title == "" || b.Author == "" {
		return ErrInvalidBook
	}
	return nil
}
