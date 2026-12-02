package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

func TestUserService(t *testing.T) {
	ctx := context.Background()
	env := newAuth(t) // registers ana@example.com as user 1
	if _, err := env.svc.Register(ctx, "bob@example.com", "password123"); err != nil {
		t.Fatal(err)
	}
	users := service.NewUserService(env.users)

	me, err := users.Me(ctx, service.Actor{UserID: 2})
	if err != nil || me.Email != "bob@example.com" {
		t.Errorf("Me() = %q, %v; want bob@example.com", me.Email, err)
	}
	if _, err := users.Me(ctx, service.Actor{UserID: 99}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Me() for a missing user: error = %v, want ErrNotFound", err)
	}

	all, err := users.List(ctx)
	if err != nil || len(all) != 2 || all[0].Email != "ana@example.com" {
		t.Errorf("List() = %v, %v; want both users in ID order", all, err)
	}
}
