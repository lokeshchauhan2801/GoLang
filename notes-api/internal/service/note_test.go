package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lokeshchauhan2801/notes-api/internal/fake"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

var (
	alice = service.Actor{UserID: 1, Role: "user"}
	bob   = service.Actor{UserID: 2, Role: "user"}
	admin = service.Actor{UserID: 3, Role: service.RoleAdmin}
)

// newNotes returns a service with one note owned by alice (ID 1).
func newNotes(t *testing.T) *service.NoteService {
	t.Helper()
	svc := service.NewNoteService(fake.NewNoteRepo())
	if _, err := svc.Create(context.Background(), alice, model.Note{Title: "Alice's note"}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	return svc
}

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name         string
		in           model.Note
		wantErr      error
		wantTitle    string
		wantPriority string
	}{
		{name: "valid", in: model.Note{Title: "Go", Priority: "high"}, wantTitle: "Go", wantPriority: "high"},
		{name: "title is trimmed", in: model.Note{Title: "  Go  "}, wantTitle: "Go", wantPriority: "medium"},
		{name: "default priority", in: model.Note{Title: "Go"}, wantTitle: "Go", wantPriority: "medium"},
		{name: "blank title", in: model.Note{Title: "   "}, wantErr: service.ErrInvalidTitle},
		{name: "empty title", in: model.Note{}, wantErr: service.ErrInvalidTitle},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewNoteService(fake.NewNoteRepo())
			// UserID in the input must be ignored: the owner comes from the actor.
			tt.in.UserID = 99
			n, err := svc.Create(context.Background(), alice, tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if n.Title != tt.wantTitle || n.Priority != tt.wantPriority {
				t.Errorf("got title %q priority %q, want %q %q", n.Title, n.Priority, tt.wantTitle, tt.wantPriority)
			}
			if n.UserID != alice.UserID {
				t.Errorf("UserID = %d, want %d (from the actor)", n.UserID, alice.UserID)
			}
		})
	}
}

func TestGetOwnership(t *testing.T) {
	tests := []struct {
		name    string
		actor   service.Actor
		id      uint
		wantErr error
	}{
		{"owner", alice, 1, nil},
		{"other user", bob, 1, service.ErrForbidden},
		{"admin", admin, 1, nil},
		{"missing", alice, 42, service.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newNotes(t).Get(context.Background(), tt.actor, tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateOwnership(t *testing.T) {
	tests := []struct {
		name    string
		actor   service.Actor
		id      uint
		title   string
		wantErr error
	}{
		{"owner", alice, 1, "Updated", nil},
		{"other user", bob, 1, "Hacked", service.ErrForbidden},
		{"admin cannot edit others' notes", admin, 1, "Moderated", service.ErrForbidden},
		{"missing", alice, 42, "x", service.ErrNotFound},
		{"blank title", alice, 1, " ", service.ErrInvalidTitle},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			svc := newNotes(t)
			_, err := svc.Update(ctx, tt.actor, tt.id, model.Note{Title: tt.title, Priority: "low"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, tt.wantErr)
			}
			n, _ := svc.Get(ctx, alice, 1)
			wantTitle := "Alice's note"
			if tt.wantErr == nil {
				wantTitle = tt.title
			}
			if n.Title != wantTitle {
				t.Errorf("stored title = %q, want %q", n.Title, wantTitle)
			}
		})
	}
}

func TestDeleteOwnership(t *testing.T) {
	tests := []struct {
		name    string
		actor   service.Actor
		id      uint
		wantErr error
	}{
		{"owner", alice, 1, nil},
		{"other user", bob, 1, service.ErrForbidden},
		{"admin may delete any note", admin, 1, nil},
		{"missing", alice, 42, service.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			svc := newNotes(t)
			err := svc.Delete(ctx, tt.actor, tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, want %v", err, tt.wantErr)
			}
			_, getErr := svc.Get(ctx, alice, 1)
			stillThere := getErr == nil
			if wantThere := tt.wantErr != nil; stillThere != wantThere {
				t.Errorf("note still there = %v, want %v", stillThere, wantThere)
			}
		})
	}
}

func TestList(t *testing.T) {
	ctx := context.Background()
	svc := service.NewNoteService(fake.NewNoteRepo())
	for _, title := range []string{"Go basics", "Shopping", "Advanced go"} {
		if _, err := svc.Create(ctx, alice, model.Note{Title: title}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Create(ctx, bob, model.Note{Title: "Bob's go note"}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		actor   service.Actor
		search  string
		sort    string
		want    string
		wantErr error
	}{
		{name: "own notes, newest first", actor: alice, want: "Advanced go|Shopping|Go basics"},
		{name: "oldest first", actor: alice, sort: "oldest", want: "Go basics|Shopping|Advanced go"},
		{name: "by title", actor: alice, sort: "title", want: "Advanced go|Go basics|Shopping"},
		{name: "search is trimmed and case-insensitive", actor: alice, search: " GO ", want: "Advanced go|Go basics"},
		{name: "never shows other users' notes", actor: bob, want: "Bob's go note"},
		{name: "unknown sort", actor: alice, sort: "title; DROP TABLE notes", wantErr: service.ErrInvalidSort},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notes, err := svc.List(ctx, tt.actor, tt.search, tt.sort)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, want %v", err, tt.wantErr)
			}
			var titles []string
			for _, n := range notes {
				titles = append(titles, n.Title)
			}
			if got := strings.Join(titles, "|"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
