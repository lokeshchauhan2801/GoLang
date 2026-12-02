package service

import (
	"context"
	"errors"
	"strings"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/pkg/response"
)

const defaultPriority = "medium"

// Allowed values for ?sort=.
const (
	SortNewest = "newest"
	SortOldest = "oldest"
	SortTitle  = "title"
)

var (
	ErrNotFound     = errors.New("note not found")
	ErrInvalidTitle = response.BadRequest("invalid_title", "title must not be blank")
	ErrInvalidSort  = response.BadRequest("invalid_sort", "sort must be one of: newest, oldest, title")
)

// NoteRepository is the storage the service needs. Implementations return
// ErrNotFound for missing IDs.
type NoteRepository interface {
	List(ctx context.Context, userID uint, search, sort string) ([]model.Note, error)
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

// List returns only the caller's own notes. sort must be empty or one of
// SortNewest, SortOldest, SortTitle.
func (s *NoteService) List(ctx context.Context, actor Actor, search, sort string) ([]model.Note, error) {
	switch sort {
	case "":
		sort = SortNewest
	case SortNewest, SortOldest, SortTitle:
	default:
		return nil, ErrInvalidSort
	}
	return s.repo.List(ctx, actor.UserID, strings.TrimSpace(search), sort)
}

// Get returns a note the caller owns (admins may read any note).
func (s *NoteService) Get(ctx context.Context, actor Actor, id uint) (model.Note, error) {
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Note{}, err
	}
	if n.UserID != actor.UserID && !actor.IsAdmin() {
		return model.Note{}, ErrForbidden
	}
	return n, nil
}

// Create stores a note owned by the caller. The owner always comes from the
// token, never from the request body.
func (s *NoteService) Create(ctx context.Context, actor Actor, in model.Note) (model.Note, error) {
	if err := normalize(&in); err != nil {
		return model.Note{}, err
	}
	in.UserID = actor.UserID
	return s.repo.Create(ctx, in)
}

// Update changes a note; only its owner may do this.
func (s *NoteService) Update(ctx context.Context, actor Actor, id uint, in model.Note) (model.Note, error) {
	if err := normalize(&in); err != nil {
		return model.Note{}, err
	}
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Note{}, err
	}
	if n.UserID != actor.UserID {
		return model.Note{}, ErrForbidden
	}
	n.Title = in.Title
	n.Content = in.Content
	n.Priority = in.Priority
	return s.repo.Update(ctx, n)
}

// Delete removes a note; its owner or an admin may do this.
func (s *NoteService) Delete(ctx context.Context, actor Actor, id uint) error {
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if n.UserID != actor.UserID && !actor.IsAdmin() {
		return ErrForbidden
	}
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
