// Package fake provides in-memory repositories for tests. They follow the
// same contracts as the GORM repositories (ErrNotFound, ErrEmailTaken,
// single-use refresh tokens) and are safe for concurrent use.
package fake

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

// UserRepo is an in-memory service.UserRepository.
type UserRepo struct {
	mu     sync.Mutex
	users  map[uint]model.User
	nextID uint
}

func NewUserRepo() *UserRepo {
	return &UserRepo{users: map[uint]model.User{}, nextID: 1}
}

func (r *UserRepo) Create(_ context.Context, u model.User) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return model.User{}, service.ErrEmailTaken
		}
	}
	u.ID = r.nextID
	r.nextID++
	u.CreatedAt = time.Now()
	r.users[u.ID] = u
	return u, nil
}

func (r *UserRepo) GetByEmail(_ context.Context, email string) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return model.User{}, service.ErrNotFound
}

func (r *UserRepo) GetByID(_ context.Context, id uint) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return model.User{}, service.ErrNotFound
	}
	return u, nil
}

func (r *UserRepo) List(_ context.Context) ([]model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// SetRole changes a user's role, e.g. to make an admin in a test.
func (r *UserRepo) SetRole(id uint, role string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := r.users[id]
	u.Role = role
	r.users[id] = u
}

// Delete removes a user, e.g. to test a token for a deleted account.
func (r *UserRepo) Delete(id uint) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.users, id)
}

// TokenRepo is an in-memory service.RefreshTokenRepository.
type TokenRepo struct {
	mu     sync.Mutex
	tokens map[string]model.RefreshToken
}

func NewTokenRepo() *TokenRepo {
	return &TokenRepo{tokens: map[string]model.RefreshToken{}}
}

func (r *TokenRepo) Create(_ context.Context, t model.RefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens[t.TokenHash] = t
	return nil
}

func (r *TokenRepo) Consume(_ context.Context, hash string) (model.RefreshToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tokens[hash]
	if !ok {
		return model.RefreshToken{}, service.ErrNotFound
	}
	delete(r.tokens, hash)
	return t, nil
}

func (r *TokenRepo) DeleteByHash(_ context.Context, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tokens, hash)
	return nil
}

// Len returns how many refresh tokens are stored.
func (r *TokenRepo) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.tokens)
}

// NoteRepo is an in-memory service.NoteRepository.
type NoteRepo struct {
	mu     sync.Mutex
	notes  map[uint]model.Note
	nextID uint
	clock  time.Time
}

func NewNoteRepo() *NoteRepo {
	return &NoteRepo{notes: map[uint]model.Note{}, nextID: 1, clock: time.Unix(1_700_000_000, 0)}
}

// List mirrors the GORM query: own notes, case-insensitive title search,
// and the same sort orders (unknown sorts fall back to newest).
func (r *NoteRepo) List(_ context.Context, userID uint, search, sortBy string) ([]model.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []model.Note
	for _, n := range r.notes {
		if n.UserID != userID {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(n.Title), strings.ToLower(search)) {
			continue
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		switch sortBy {
		case service.SortOldest:
			return out[i].ID < out[j].ID
		case service.SortTitle:
			return out[i].Title < out[j].Title
		default:
			return out[i].ID > out[j].ID
		}
	})
	return out, nil
}

func (r *NoteRepo) Get(_ context.Context, id uint) (model.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return model.Note{}, service.ErrNotFound
	}
	return n, nil
}

func (r *NoteRepo) Create(_ context.Context, n model.Note) (model.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n.ID = r.nextID
	r.nextID++
	// Each note is one second newer than the last, so ordering is stable.
	r.clock = r.clock.Add(time.Second)
	n.CreatedAt, n.UpdatedAt = r.clock, r.clock
	r.notes[n.ID] = n
	return n, nil
}

func (r *NoteRepo) Update(_ context.Context, n model.Note) (model.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[n.ID]; !ok {
		return model.Note{}, service.ErrNotFound
	}
	r.notes[n.ID] = n
	return n, nil
}

func (r *NoteRepo) Delete(_ context.Context, id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return service.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}
