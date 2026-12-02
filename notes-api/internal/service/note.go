package service

import (
	"context"
	"errors"
	"strings"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/pkg/response"
)

const defaultPriority = "medium"

var (
	ErrNotFound     = errors.New("note not found")
	ErrInvalidTitle = response.BadRequest("invalid_title", "title must not be blank")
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

func (s *NoteService) Create(ctx context.Context, in model.Note) (model.Note, error) {
	if err := normalize(&in); err != nil {
		return model.Note{}, err
	}
	return s.repo.Create(ctx, in)
}

func (s *NoteService) Update(ctx context.Context, id uint, in model.Note) (model.Note, error) {
	if err := normalize(&in); err != nil {
		return model.Note{}, err
	}
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Note{}, err
	}
	n.Title = in.Title
	n.Content = in.Content
	n.Priority = in.Priority
	return s.repo.Update(ctx, n)
}

func (s *NoteService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

// normalize applies the note rules: a title that is not blank once trimmed,
// and a default priority.
func normalize(n *model.Note) error {
	n.Title = strings.TrimSpace(n.Title)
	if n.Title == "" {
		return ErrInvalidTitle
	}
	if n.Priority == "" {
		n.Priority = defaultPriority
	}
	return nil
}
