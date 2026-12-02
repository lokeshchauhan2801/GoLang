package service

import (
	"context"
	"errors"
	"strings"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
)

var (
	ErrNotFound     = errors.New("note not found")
	ErrInvalidTitle = errors.New("title must not be blank")
)

// NoteRepository is the storage the service needs. Implementations return
// ErrNotFound for missing IDs.
type NoteRepository interface {
	List(ctx context.Context, search string) ([]model.Note, error)
	Get(ctx context.Context, id uint) (model.Note, error)
	Create(ctx context.Context, n model.Note) (model.Note, error)
	Update(ctx context.Context, n model.Note) (model.Note, error)
	Delete(ctx context.Context, id uint) error
}

type NoteService struct {
	repo NoteRepository
}

func NewNoteService(repo NoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

func (s *NoteService) List(ctx context.Context, search string) ([]model.Note, error) {
	return s.repo.List(ctx, strings.TrimSpace(search))
}

func (s *NoteService) Get(ctx context.Context, id uint) (model.Note, error) {
	return s.repo.Get(ctx, id)
}

func (s *NoteService) Create(ctx context.Context, title, content string) (model.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Note{}, ErrInvalidTitle
	}
	return s.repo.Create(ctx, model.Note{Title: title, Content: content})
}

func (s *NoteService) Update(ctx context.Context, id uint, title, content string) (model.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Note{}, ErrInvalidTitle
	}
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Note{}, err
	}
	n.Title = title
	n.Content = content
	return s.repo.Update(ctx, n)
}

func (s *NoteService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
