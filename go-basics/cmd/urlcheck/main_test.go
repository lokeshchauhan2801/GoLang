package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckConcurrent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/slow":
			time.Sleep(200 * time.Millisecond)
		}
	}))
	defer srv.Close()

	urls := []string{srv.URL + "/ok", srv.URL + "/missing", srv.URL + "/ok2"}
	got := checkConcurrent(context.Background(), srv.Client(), urls, 2)
	if len(got) != len(urls) {
		t.Fatalf("got %d results, want %d", len(got), len(urls))
	}
	status := map[string]int{}
	for _, r := range got {
		status[r.URL] = r.Status
	}
	if status[srv.URL+"/ok"] != 200 || status[srv.URL+"/missing"] != 404 {
		t.Errorf("unexpected statuses: %v", status)
	}
}

func TestCheckTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	got := checkConcurrent(ctx, srv.Client(), []string{srv.URL + "/a", srv.URL + "/b"}, 2)
	for _, r := range got {
		if !errors.Is(r.Err, context.DeadlineExceeded) {
			t.Errorf("%s: err = %v, want deadline exceeded", r.URL, r.Err)
		}
	}
}
