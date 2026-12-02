package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/fake"
	"github.com/lokeshchauhan2801/notes-api/internal/handler"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"golang.org/x/crypto/bcrypt"
)

const (
	testSecret    = "test-secret-that-is-at-least-32-chars"
	allowedOrigin = "http://localhost:3000"
)

type testServer struct {
	t      *testing.T
	router *gin.Engine
	users  *fake.UserRepo
}

// newTestRouter builds the real router (all middleware and routes) on top of
// in-memory repositories. Rate limits are high unless loginLimit is given.
func newTestRouter(t *testing.T, loginLimit ...int) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	users := fake.NewUserRepo()
	limit := 1000
	if len(loginLimit) > 0 {
		limit = loginLimit[0]
	}
	r, err := handler.NewRouter(handler.RouterConfig{
		CORSAllowedOrigins: []string{allowedOrigin},
		GlobalRateLimit:    1000,
		LoginRateLimit:     limit,
	}, handler.Services{
		Auth:  service.NewAuthService(users, fake.NewTokenRepo(), testSecret, service.WithBcryptCost(bcrypt.MinCost)),
		Users: service.NewUserService(users),
		Notes: service.NewNoteService(fake.NewNoteRepo()),
	})
	if err != nil {
		t.Fatal(err)
	}
	return &testServer{t: t, router: r, users: users}
}

// do sends a request and returns the recorder. token may be empty.
func (s *testServer) do(method, path, token, body string) *httptest.ResponseRecorder {
	s.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)
	return w
}

// register creates a user and returns its access and refresh tokens.
func (s *testServer) register(email string) (access, refresh string) {
	s.t.Helper()
	body := `{"email":"` + email + `","password":"password123"}`
	if w := s.do("POST", "/api/v1/auth/register", "", body); w.Code != http.StatusCreated {
		s.t.Fatalf("register %s: %d %s", email, w.Code, w.Body)
	}
	w := s.do("POST", "/api/v1/auth/login", "", body)
	if w.Code != http.StatusOK {
		s.t.Fatalf("login %s: %d %s", email, w.Code, w.Body)
	}
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	decode(s.t, w, &tok)
	return tok.AccessToken, tok.RefreshToken
}

func decode(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}

type tc struct {
	name     string
	method   string
	path     string
	token    string
	body     string
	wantCode int
	wantErr  string // expected error "code" field, if an error
}

// run checks status codes, and that every error uses the standard shape.
func (s *testServer) run(t *testing.T, cases []tc) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := s.do(c.method, c.path, c.token, c.body)
			if w.Code != c.wantCode {
				t.Fatalf("status = %d, want %d; body %s", w.Code, c.wantCode, w.Body)
			}
			if c.wantErr == "" {
				return
			}
			var e errorBody
			decode(t, w, &e)
			if e.Code != c.wantErr || e.Message == "" || e.Details == nil {
				t.Errorf("error body = %+v, want code %q with message and details", e, c.wantErr)
			}
		})
	}
}

func TestAuthEndpoints(t *testing.T) {
	s := newTestRouter(t)
	access, refresh := s.register("ana@example.com")
	creds := `{"email":"ana@example.com","password":"password123"}`

	s.run(t, []tc{
		{"register 201", "POST", "/api/v1/auth/register", "", `{"email":"bob@example.com","password":"password123"}`, 201, ""},
		{"register 400 invalid input", "POST", "/api/v1/auth/register", "", `{"email":"nope","password":"short"}`, 400, "validation_failed"},
		{"register 400 not json", "POST", "/api/v1/auth/register", "", `{`, 400, "invalid_json"},
		{"register 409 duplicate", "POST", "/api/v1/auth/register", "", creds, 409, "email_taken"},

		{"login 200", "POST", "/api/v1/auth/login", "", creds, 200, ""},
		{"login 400", "POST", "/api/v1/auth/login", "", `{"email":"ana@example.com"}`, 400, "validation_failed"},
		{"login 401 wrong password", "POST", "/api/v1/auth/login", "", `{"email":"ana@example.com","password":"wrong-pass"}`, 401, "invalid_credentials"},
		{"login 401 unknown email", "POST", "/api/v1/auth/login", "", `{"email":"x@example.com","password":"password123"}`, 401, "invalid_credentials"},

		{"me 200", "GET", "/api/v1/auth/me", access, "", 200, ""},
		{"me 401 no token", "GET", "/api/v1/auth/me", "", "", 401, "unauthorized"},
		{"me 401 bad token", "GET", "/api/v1/auth/me", "garbage", "", 401, "unauthorized"},

		{"refresh 400", "POST", "/api/v1/auth/refresh", "", `{}`, 400, "validation_failed"},
		{"refresh 200", "POST", "/api/v1/auth/refresh", "", `{"refresh_token":"` + refresh + `"}`, 200, ""},
		{"refresh 401 reused token", "POST", "/api/v1/auth/refresh", "", `{"refresh_token":"` + refresh + `"}`, 401, "invalid_refresh_token"},

		{"logout 400", "POST", "/api/v1/auth/logout", "", `{}`, 400, "validation_failed"},
		{"logout 204", "POST", "/api/v1/auth/logout", "", `{"refresh_token":"anything"}`, 204, ""},
	})

	t.Run("register never returns the password hash", func(t *testing.T) {
		w := s.do("POST", "/api/v1/auth/register", "", `{"email":"carl@example.com","password":"password123"}`)
		if body := w.Body.String(); strings.Contains(body, "$2a$") || strings.Contains(strings.ToLower(body), "password") {
			t.Errorf("response leaks the password or hash: %s", body)
		}
	})

	t.Run("me returns the caller", func(t *testing.T) {
		var u struct {
			ID    uint   `json:"id"`
			Email string `json:"email"`
			Role  string `json:"role"`
		}
		decode(t, s.do("GET", "/api/v1/auth/me", access, ""), &u)
		if u.ID != 1 || u.Email != "ana@example.com" || u.Role != "user" {
			t.Errorf("me = %+v", u)
		}
	})

	t.Run("logout then refresh is 401", func(t *testing.T) {
		_, r := s.register("dan@example.com")
		s.do("POST", "/api/v1/auth/logout", "", `{"refresh_token":"`+r+`"}`)
		if w := s.do("POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+r+`"}`); w.Code != 401 {
			t.Errorf("status = %d, want 401", w.Code)
		}
	})
}

func TestAdminEndpoints(t *testing.T) {
	s := newTestRouter(t)
	user, _ := s.register("ana@example.com")
	s.register("root@example.com")
	s.users.SetRole(2, service.RoleAdmin)
	admin, _ := s.login("root@example.com")

	s.run(t, []tc{
		{"users 200 admin", "GET", "/api/v1/admin/users", admin, "", 200, ""},
		{"users 403 normal user", "GET", "/api/v1/admin/users", user, "", 403, "forbidden"},
		{"users 401 no token", "GET", "/api/v1/admin/users", "", "", 401, "unauthorized"},
	})

	var list []map[string]any
	decode(t, s.do("GET", "/api/v1/admin/users", admin, ""), &list)
	if len(list) != 2 {
		t.Errorf("got %d users, want 2", len(list))
	}
}

// login logs in an existing user again (e.g. after a role change, so the
// new token carries the new role).
func (s *testServer) login(email string) (access, refresh string) {
	s.t.Helper()
	w := s.do("POST", "/api/v1/auth/login", "", `{"email":"`+email+`","password":"password123"}`)
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	decode(s.t, w, &tok)
	return tok.AccessToken, tok.RefreshToken
}

func TestNoteEndpoints(t *testing.T) {
	s := newTestRouter(t)
	ana, _ := s.register("ana@example.com")
	bob, _ := s.register("bob@example.com")
	s.register("root@example.com")
	s.users.SetRole(3, service.RoleAdmin)
	admin, _ := s.login("root@example.com")

	// Note 1 and 2 belong to ana, note 3 to bob.
	for _, c := range []struct{ token, title string }{{ana, "Learn Go"}, {ana, "Shopping"}, {bob, "Bob's note"}} {
		if w := s.do("POST", "/api/v1/notes", c.token, `{"title":"`+c.title+`"}`); w.Code != 201 {
			t.Fatalf("setup create: %d %s", w.Code, w.Body)
		}
	}

	s.run(t, []tc{
		{"create 201", "POST", "/api/v1/notes", ana, `{"title":"New","content":"x","priority":"high"}`, 201, ""},
		{"create 400 title too short", "POST", "/api/v1/notes", ana, `{"title":"x"}`, 400, "validation_failed"},
		{"create 400 bad priority", "POST", "/api/v1/notes", ana, `{"title":"Ok","priority":"urgent"}`, 400, "validation_failed"},
		{"create 400 blank title", "POST", "/api/v1/notes", ana, `{"title":"   "}`, 400, "invalid_title"},
		{"create 401", "POST", "/api/v1/notes", "", `{"title":"New"}`, 401, "unauthorized"},

		{"list 200", "GET", "/api/v1/notes", ana, "", 200, ""},
		{"list 400 bad sort", "GET", "/api/v1/notes?sort=evil", ana, "", 400, "invalid_sort"},
		{"list 401", "GET", "/api/v1/notes", "", "", 401, "unauthorized"},

		{"get 200 owner", "GET", "/api/v1/notes/1", ana, "", 200, ""},
		{"get 200 admin", "GET", "/api/v1/notes/1", admin, "", 200, ""},
		{"get 403 other user", "GET", "/api/v1/notes/1", bob, "", 403, "forbidden"},
		{"get 404", "GET", "/api/v1/notes/999", ana, "", 404, "not_found"},
		{"get 400 bad id", "GET", "/api/v1/notes/abc", ana, "", 400, "invalid_id"},
		{"get 401", "GET", "/api/v1/notes/1", "", "", 401, "unauthorized"},

		{"update 200", "PUT", "/api/v1/notes/1", ana, `{"title":"Learn Go well"}`, 200, ""},
		{"update 400", "PUT", "/api/v1/notes/1", ana, `{"title":""}`, 400, "validation_failed"},
		{"update 403 other user", "PUT", "/api/v1/notes/1", bob, `{"title":"Hacked"}`, 403, "forbidden"},
		{"update 404", "PUT", "/api/v1/notes/999", ana, `{"title":"Nope"}`, 404, "not_found"},
		{"update 401", "PUT", "/api/v1/notes/1", "", `{"title":"Nope"}`, 401, "unauthorized"},

		{"delete 403 other user", "DELETE", "/api/v1/notes/1", bob, "", 403, "forbidden"},
		{"delete 404", "DELETE", "/api/v1/notes/999", ana, "", 404, "not_found"},
		{"delete 400 bad id", "DELETE", "/api/v1/notes/0", ana, "", 400, "invalid_id"},
		{"delete 401", "DELETE", "/api/v1/notes/1", "", "", 401, "unauthorized"},
		{"delete 204 owner", "DELETE", "/api/v1/notes/1", ana, "", 204, ""},
		{"delete 204 admin deletes bob's note", "DELETE", "/api/v1/notes/3", admin, "", 204, ""},
	})

	t.Run("list shows only own notes and supports search", func(t *testing.T) {
		var notes []struct {
			Title string `json:"title"`
		}
		decode(t, s.do("GET", "/api/v1/notes?search=shop", ana, ""), &notes)
		if len(notes) != 1 || notes[0].Title != "Shopping" {
			t.Errorf("ana search = %+v", notes)
		}
		decode(t, s.do("GET", "/api/v1/notes", bob, ""), &notes)
		if len(notes) != 0 {
			t.Errorf("bob sees %+v, want none", notes)
		}
	})

	t.Run("owner comes from the token, not the body", func(t *testing.T) {
		w := s.do("POST", "/api/v1/notes", bob, `{"title":"Sneaky","user_id":1}`)
		var n struct {
			ID uint `json:"id"`
		}
		decode(t, w, &n)
		if s.do("GET", "/api/v1/notes/"+itoa(n.ID), ana, "").Code != 403 {
			t.Error("note created by bob is readable by ana")
		}
	})

	t.Run("validation details name each field", func(t *testing.T) {
		var e errorBody
		decode(t, s.do("POST", "/api/v1/notes", ana, `{"priority":"urgent"}`), &e)
		if e.Details["title"] != "is required" || e.Details["priority"] == "" {
			t.Errorf("details = %v", e.Details)
		}
	})
}

func TestMiddlewareThroughRouter(t *testing.T) {
	s := newTestRouter(t)

	t.Run("ping 200 with security headers", func(t *testing.T) {
		w := s.do("GET", "/ping", "", "")
		if w.Code != 200 || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("status %d headers %v", w.Code, w.Header())
		}
	})

	t.Run("panic returns the standard 500 and the server keeps working", func(t *testing.T) {
		var e errorBody
		w := s.do("GET", "/panic", "", "")
		decode(t, w, &e)
		if w.Code != 500 || e.Code != "internal_error" || strings.Contains(w.Body.String(), "goroutine") {
			t.Errorf("status %d body %s", w.Code, w.Body)
		}
		if s.do("GET", "/ping", "", "").Code != 200 {
			t.Error("server did not keep working after a panic")
		}
	})

	t.Run("unknown route 404", func(t *testing.T) {
		if w := s.do("GET", "/nope", "", ""); w.Code != 404 {
			t.Errorf("status = %d", w.Code)
		}
	})

	t.Run("CORS preflight", func(t *testing.T) {
		for origin, want := range map[string]string{allowedOrigin: allowedOrigin, "http://evil.example": ""} {
			req := httptest.NewRequest("OPTIONS", "/api/v1/notes", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", "POST")
			w := httptest.NewRecorder()
			s.router.ServeHTTP(w, req)
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != want {
				t.Errorf("origin %s: Allow-Origin = %q, want %q", origin, got, want)
			}
		}
	})

	t.Run("sixth login in a minute is 429", func(t *testing.T) {
		limited := newTestRouter(t, 5)
		body := `{"email":"x@example.com","password":"password123"}`
		for i := 1; i <= 5; i++ {
			if w := limited.do("POST", "/api/v1/auth/login", "", body); w.Code != 401 {
				t.Fatalf("attempt %d: status %d", i, w.Code)
			}
		}
		var e errorBody
		w := limited.do("POST", "/api/v1/auth/login", "", body)
		decode(t, w, &e)
		if w.Code != 429 || e.Code != "rate_limited" {
			t.Errorf("attempt 6: status %d body %s", w.Code, w.Body)
		}
	})
}

func TestHealthEndpoints(t *testing.T) {
	newRouter := func(ready func(context.Context) error) *gin.Engine {
		r, err := handler.NewRouter(handler.RouterConfig{
			CORSAllowedOrigins: []string{allowedOrigin},
			GlobalRateLimit:    100, LoginRateLimit: 5,
			Ready: ready,
		}, handler.Services{
			Auth:  service.NewAuthService(fake.NewUserRepo(), fake.NewTokenRepo(), testSecret),
			Users: service.NewUserService(fake.NewUserRepo()),
			Notes: service.NewNoteService(fake.NewNoteRepo()),
		})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	get := func(r *gin.Engine, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}

	up := newRouter(func(context.Context) error { return nil })
	down := newRouter(func(context.Context) error { return errors.New("connection refused") })

	tests := []struct {
		name   string
		router *gin.Engine
		path   string
		want   int
	}{
		{"healthz with database up", up, "/healthz", 200},
		{"readyz with database up", up, "/readyz", 200},
		{"healthz stays 200 when database is down", down, "/healthz", 200},
		{"readyz 503 when database is down", down, "/readyz", 503},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := get(tt.router, tt.path)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
			if w.Header().Get("X-Request-ID") == "" {
				t.Error("response has no X-Request-ID")
			}
		})
	}
}

func TestSlowEndpoint(t *testing.T) {
	s := newTestRouter(t)
	w := s.do("GET", "/slow", "", "")
	if w.Code != 200 {
		t.Errorf("status = %d, want 200", w.Code)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest("GET", "/slow", nil).WithContext(ctx)
	r, _ := handler.NewRouter(handler.RouterConfig{
		CORSAllowedOrigins: []string{allowedOrigin}, GlobalRateLimit: 10, LoginRateLimit: 5,
		SlowDelay: time.Hour,
	}, handler.Services{})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req) // returns at once because the client went away
}

func TestNewRouterRejectsBadProxy(t *testing.T) {
	_, err := handler.NewRouter(handler.RouterConfig{
		CORSAllowedOrigins: []string{allowedOrigin},
		TrustedProxies:     []string{"not-an-ip"},
		GlobalRateLimit:    1, LoginRateLimit: 1,
	}, handler.Services{})
	if err == nil {
		t.Error("want an error for an invalid trusted proxy")
	}
}

func itoa(n uint) string {
	b, _ := json.Marshal(n)
	return string(b)
}
