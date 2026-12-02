package service

import (
	"context"
	"errors"

	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidBook    = errors.New("title and author_id are required")
	ErrAuthorNotFound = errors.New("author does not exist")
)

// BookRepository is the storage the book service needs. It is declared here,
// where it is used, so the service depends on behaviour rather than a
// concrete store. Implementations return ErrNotFound for missing IDs.
type BookRepository interface {
	List(ctx context.Context, author string) ([]model.Book, error)
	Get(ctx context.Context, id uint) (model.Book, error)
	Create(ctx context.Context, b model.Book) (model.Book, error)
	Update(ctx context.Context, id uint, b model.Book) (model.Book, error)
	Delete(ctx context.Context, id uint) error
}

type BookService struct {
	books   BookRepository
	authors AuthorRepository
}

func NewBookService(books BookRepository, authors AuthorRepository) *BookService {
	return &BookService{books: books, authors: authors}
}

func (s *BookService) List(ctx context.Context, author string) ([]model.Book, error) {
	return s.books.List(ctx, author)
}

func (s *BookService) Get(ctx context.Context, id uint) (model.Book, error) {
	return s.books.Get(ctx, id)
}

func (s *BookService) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := s.validate(ctx, b); err != nil {
		return model.Book{}, err
	}
	return s.books.Create(ctx, b)
}

func (s *BookService) Update(ctx context.Context, id uint, b model.Book) (model.Book, error) {
	if err := s.validate(ctx, b); err != nil {
		return model.Book{}, err
	}
	return s.books.Update(ctx, id, b)
}

func (s *BookService) Delete(ctx context.Context, id uint) error {
	return s.books.Delete(ctx, id)
}

// validate holds the book rules: a book needs a title and an existing author.
func (s *BookService) validate(ctx context.Context, b model.Book) error {
	if b.Title == "" || b.AuthorID == 0 {
		return ErrInvalidBook
	}
	if _, err := s.authors.Get(ctx, b.AuthorID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrAuthorNotFound
		}
		return err
	}
	return nil
}
