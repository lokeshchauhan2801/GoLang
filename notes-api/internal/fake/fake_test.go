package fake

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

// The service and handler tests are only as good as these fakes, so this
// checks that each fake keeps the same contract as its GORM repository.

var (
	_ service.UserRepository         = (*UserRepo)(nil)
	_ service.RefreshTokenRepository = (*TokenRepo)(nil)
	_ service.NoteRepository         = (*NoteRepo)(nil)
)

func TestUserRepoContract(t *testing.T) {
	ctx := context.Background()
	r := NewUserRepo()

	a, err := r.Create(ctx, model.User{Email: "a@x.com", Role: "user"})
	if err != nil || a.ID != 1 || a.CreatedAt.IsZero() {
		t.Fatalf("Create() = %+v, %v", a, err)
	}
	if _, err := r.Create(ctx, model.User{Email: "a@x.com"}); !errors.Is(err, service.ErrEmailTaken) {
		t.Errorf("duplicate email: %v, want ErrEmailTaken", err)
	}
	if _, err := r.Create(ctx, model.User{Email: "b@x.com"}); err != nil {
		t.Fatal(err)
	}

	if u, err := r.GetByEmail(ctx, "a@x.com"); err != nil || u.ID != 1 {
		t.Errorf("GetByEmail() = %+v, %v", u, err)
	}
	if _, err := r.GetByEmail(ctx, "none@x.com"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetByEmail(missing): %v, want ErrNotFound", err)
	}
	if _, err := r.GetByID(ctx, 9); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetByID(missing): %v, want ErrNotFound", err)
	}

	r.SetRole(2, service.RoleAdmin)
	all, _ := r.List(ctx)
	if len(all) != 2 || all[0].ID != 1 || all[1].Role != service.RoleAdmin {
		t.Errorf("List() = %+v", all)
	}

	r.Delete(1)
	if _, err := r.GetByID(ctx, 1); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetByID after Delete: %v, want ErrNotFound", err)
	}
}

func TestTokenRepoContract(t *testing.T) {
	ctx := context.Background()
	r := NewTokenRepo()

	if err := r.Create(ctx, model.RefreshToken{UserID: 1, TokenHash: "h1"}); err != nil {
		t.Fatal(err)
	}
	if r.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", r.Len())
	}
	if tok, err := r.Consume(ctx, "h1"); err != nil || tok.UserID != 1 {
		t.Errorf("Consume() = %+v, %v", tok, err)
	}
	if _, err := r.Consume(ctx, "h1"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("second Consume: %v, want ErrNotFound (single use)", err)
	}

	_ = r.Create(ctx, model.RefreshToken{TokenHash: "h2"})
	if err := r.DeleteByHash(ctx, "h2"); err != nil || r.Len() != 0 {
		t.Errorf("DeleteByHash: %v, Len %d", err, r.Len())
	}
	if err := r.DeleteByHash(ctx, "missing"); err != nil {
		t.Errorf("DeleteByHash(missing): %v, want nil", err)
	}
}

func TestNoteRepoContract(t *testing.T) {
	ctx := context.Background()
	r := NewNoteRepo()
	for _, n := range []model.Note{
		{UserID: 1, Title: "b go"},
		{UserID: 1, Title: "a note"},
		{UserID: 2, Title: "c go"},
		{UserID: 1, Title: "C GO"},
	} {
		if _, err := r.Create(ctx, n); err != nil {
			t.Fatal(err)
		}
	}

	titles := func(sortBy, search string) string {
		notes, _ := r.List(ctx, 1, search, sortBy)
		var out []string
		for _, n := range notes {
			out = append(out, n.Title)
		}
		return strings.Join(out, "|")
	}
	tests := []struct{ sort, search, want string }{
		{service.SortNewest, "", "C GO|a note|b go"},
		{service.SortOldest, "", "b go|a note|C GO"},
		{service.SortTitle, "", "C GO|a note|b go"},
		{"unknown", "", "C GO|a note|b go"},
		{service.SortOldest, "Go", "b go|C GO"},
	}
	for _, tt := range tests {
		if got := titles(tt.sort, tt.search); got != tt.want {
			t.Errorf("List(sort=%q, search=%q) = %q, want %q", tt.sort, tt.search, got, tt.want)
		}
	}

	n, _ := r.Get(ctx, 1)
	if n.CreatedAt.IsZero() || n.UserID != 1 {
		t.Errorf("Get() = %+v", n)
	}
	n.Title = "changed"
	if _, err := r.Update(ctx, n); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Get(ctx, 1); got.Title != "changed" {
		t.Errorf("Update not stored: %q", got.Title)
	}
	missing := n
	missing.ID = 99
	if _, err := r.Update(ctx, missing); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Update(missing): %v, want ErrNotFound", err)
	}
	if err := r.Delete(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, 1); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Get after Delete: %v, want ErrNotFound", err)
	}
	if err := r.Delete(ctx, 1); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Delete(missing): %v, want ErrNotFound", err)
	}
}
