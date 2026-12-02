package repository

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lokeshchauhan2801/notes-api/internal/database"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"gorm.io/gorm"
)

// These are integration tests: they run real SQL against PostgreSQL, because
// fakes cannot catch SQL or migration mistakes. Start a test database with
//
//	docker run --name notes-test-db -e POSTGRES_USER=notes -e POSTGRES_PASSWORD=notes \
//	  -e POSTGRES_DB=notes_test -p 5434:5432 -d postgres:16
//	export TEST_DATABASE_URL='postgres://notes:notes@localhost:5434/notes_test?sslmode=disable'
//
// go test ./... runs them; go test -short ./... skips them. They are also
// skipped when TEST_DATABASE_URL is not set. Each test runs inside a
// transaction that is rolled back, so no data is kept.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test: skipped with -short")
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("integration test: TEST_DATABASE_URL not set")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

func newTestRepo(t *testing.T) *GormNoteRepository {
	t.Helper()
	return NewGormNoteRepository(newTestDB(t))
}

func TestListSearchIsNotInjectable(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	const alice, bob = 900001, 900002
	for _, n := range []model.Note{
		{UserID: alice, Title: "Learn Go"},
		{UserID: alice, Title: "quote ' OR '1'='1 in a title"},
		{UserID: bob, Title: "Bob's private note"},
		{UserID: bob, Title: "bob ' OR '1'='1 too"},
	} {
		if _, err := repo.Create(ctx, n); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	tests := []struct {
		name   string
		userID uint
		search string
		want   []string
	}{
		{"classic injection matches only the literal text, own notes only",
			alice, "' OR '1'='1", []string{"quote ' OR '1'='1 in a title"}},
		{"injection from the other user",
			bob, "' OR '1'='1", []string{"bob ' OR '1'='1 too"}},
		{"drop table is just text", alice, "'; DROP TABLE notes;--", nil},
		{"normal search", alice, "go", []string{"Learn Go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notes, err := repo.List(ctx, tt.userID, tt.search, service.SortNewest)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			var got []string
			for _, n := range notes {
				if n.UserID != tt.userID {
					t.Errorf("got note %q of user %d", n.Title, n.UserID)
				}
				got = append(got, n.Title)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %q, want %q", got, tt.want)
				}
			}
		})
	}

	// The DROP TABLE attempt above must not have removed the table.
	if _, err := repo.List(ctx, alice, "", service.SortNewest); err != nil {
		t.Fatalf("notes table is gone: %v", err)
	}
}

func TestListSortUsesAllowList(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	const user = 900003
	for _, title := range []string{"b", "c", "a"} {
		if _, err := repo.Create(ctx, model.Note{UserID: user, Title: title}); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	tests := []struct {
		sort string
		want string
	}{
		{service.SortTitle, "abc"},
		{service.SortOldest, "bca"},
		{service.SortNewest, "acb"},
		{"title; DROP TABLE notes", "acb"}, // unknown values fall back to newest
	}
	for _, tt := range tests {
		t.Run(tt.sort, func(t *testing.T) {
			notes, err := repo.List(ctx, user, "", tt.sort)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			got := ""
			for _, n := range notes {
				got += n.Title
			}
			if got != tt.want {
				t.Errorf("order = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNoteCRUD(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)

	n, err := repo.Create(ctx, model.Note{UserID: 900004, Title: "Draft", Priority: "low"})
	if err != nil || n.ID == 0 {
		t.Fatalf("Create() = %+v, %v", n, err)
	}
	n.Title, n.Priority = "Final", "high"
	if _, err := repo.Update(ctx, n); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := repo.Get(ctx, n.ID)
	if err != nil || got.Title != "Final" || got.Priority != "high" {
		t.Fatalf("Get() = %+v, %v", got, err)
	}
	if err := repo.Delete(ctx, n.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.Get(ctx, n.ID); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Get after delete: %v, want ErrNotFound", err)
	}
	if err := repo.Delete(ctx, n.ID); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("second Delete: %v, want ErrNotFound", err)
	}
}

func TestUserAndRefreshTokenRepositories(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	users := NewGormUserRepository(db)
	tokens := NewGormRefreshTokenRepository(db)

	u, err := users.Create(ctx, model.User{Email: "it@example.com", PasswordHash: "x", Role: "user"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	// The unique index must turn a duplicate into ErrEmailTaken.
	if _, err := users.Create(ctx, model.User{Email: "it@example.com", PasswordHash: "y"}); !errors.Is(err, service.ErrEmailTaken) {
		t.Fatalf("duplicate Create: %v, want ErrEmailTaken", err)
	}
	if got, err := users.GetByEmail(ctx, "it@example.com"); err != nil || got.ID != u.ID {
		t.Errorf("GetByEmail() = %+v, %v", got, err)
	}
	if _, err := users.GetByID(ctx, 0); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetByID(0): %v, want ErrNotFound", err)
	}
	if all, err := users.List(ctx); err != nil || len(all) == 0 {
		t.Errorf("List() = %d users, %v", len(all), err)
	}

	tok := model.RefreshToken{UserID: u.ID, TokenHash: strings.Repeat("a", 64), ExpiresAt: time.Now().Add(time.Hour)}
	if err := tokens.Create(ctx, tok); err != nil {
		t.Fatalf("token Create: %v", err)
	}
	got, err := tokens.Consume(ctx, tok.TokenHash)
	if err != nil || got.UserID != u.ID {
		t.Fatalf("Consume() = %+v, %v", got, err)
	}
	// DELETE ... RETURNING: a token can only be consumed once.
	if _, err := tokens.Consume(ctx, tok.TokenHash); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("second Consume: %v, want ErrNotFound", err)
	}
	if err := tokens.DeleteByHash(ctx, tok.TokenHash); err != nil {
		t.Errorf("DeleteByHash of a missing token: %v", err)
	}
}
