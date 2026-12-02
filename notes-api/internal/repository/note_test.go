package repository

import (
	"context"
	"os"
	"testing"

	"github.com/lokeshchauhan2801/notes-api/internal/database"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

// These tests run real SQL, so they need PostgreSQL. They are skipped unless
// TEST_DATABASE_URL is set, for example:
//
//	TEST_DATABASE_URL=postgres://notes:notes@localhost:5432/notes?sslmode=disable go test ./internal/repository/
//
// Every test runs inside a transaction that is rolled back, so no data is kept.
func newTestRepo(t *testing.T) *GormNoteRepository {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := db.AutoMigrate(&model.Note{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	return NewGormNoteRepository(tx)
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
