package repository

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
)

// MemoryBookRepository is an in-memory book store that is safe for concurrent use.
type MemoryBookRepository struct {
	mu     sync.RWMutex
	books  map[int]model.Book
	nextID int
}

func NewMemoryBookRepository() *MemoryBookRepository {
	return &MemoryBookRepository{books: make(map[int]model.Book), nextID: 1}
}

// List returns all books sorted by ID, filtered by author when author is not empty.
func (r *MemoryBookRepository) List(ctx context.Context, author string) []model.Book {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.Book, 0, len(r.books))
	for _, b := range r.books {
		if author == "" || strings.EqualFold(b.Author, author) {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *MemoryBookRepository) Get(ctx context.Context, id int) (model.Book, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.books[id]
	return b, ok
}

func (r *MemoryBookRepository) Create(ctx context.Context, b model.Book) model.Book {
	r.mu.Lock()
	defer r.mu.Unlock()
	b.ID = r.nextID
	r.nextID++
	r.books[b.ID] = b
	return b
}

func (r *MemoryBookRepository) Update(ctx context.Context, id int, b model.Book) (model.Book, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return model.Book{}, false
	}
	b.ID = id
	r.books[id] = b
	return b, true
}

func (r *MemoryBookRepository) Delete(ctx context.Context, id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return false
	}
	delete(r.books, id)
	return true
}
