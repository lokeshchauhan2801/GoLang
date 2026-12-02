# notes-api

A notes REST API in Go: Gin, GORM and PostgreSQL, built in layers
(handler → service → repository) and configured from `.env`.

## Setup

Requirements: Go 1.25+, Docker.

```bash
# 1. Start PostgreSQL
docker run --name notes-db -e POSTGRES_USER=notes -e POSTGRES_PASSWORD=notes \
  -e POSTGRES_DB=notes -p 5432:5432 -d postgres:16

# 2. Configure
cp .env.example .env   # edit DATABASE_URL if your port or password differ

# 3. Run (connects, migrates the notes table, listens on :8080)
go run ./cmd/api
```

| Variable | Required | Default | Example |
|---|---|---|---|
| `DATABASE_URL` | yes | | `postgres://notes:notes@localhost:5432/notes?sslmode=disable` |
| `JWT_SECRET` | yes, 32+ chars | | `openssl rand -base64 48` |
| `CORS_ALLOWED_ORIGINS` | yes | | `http://localhost:3000,http://localhost:5173` (exact origins, never `*`) |
| `TRUSTED_PROXIES` | no | none | `10.0.0.0/8` (proxies whose `X-Forwarded-For` is believed) |
| `PORT` | no | `8080` | `8080` |
| `APP_ENV` | no | `development` | `production` (JSON logs, Gin release mode) |
| `LOG_LEVEL` | no | `info` | `debug`, `info`, `warn` or `error` |

The app exits with a clear message (for example `DATABASE_URL is required`)
when a setting is missing.

## Endpoints

Base URL: `http://localhost:8080/api/v1`

| Method | Path | Body | Success | Errors |
|---|---|---|---|---|
| `POST` | `/notes` | `{"title","content","priority"}` | `201` created note | `400` invalid body or blank title |
| `GET` | `/notes` | | `200` notes, newest first | |
| `GET` | `/notes?search=go` | | `200` notes whose title contains `go` (case-insensitive) | |
| `GET` | `/notes?sort=title` | | `200` sorted by `newest` (default), `oldest` or `title` | `400` any other value |
| `GET` | `/notes/:id` | | `200` note | `400` bad id, `404` not found |
| `PUT` | `/notes/:id` | `{"title","content","priority"}` | `200` updated note | `400`, `404` |
| `DELETE` | `/notes/:id` | | `204` no body | `400`, `404` |
| `POST` | `/auth/register` | `{"email","password"}` | `201` user (no password hash) | `400` invalid input, `409` email taken |
| `POST` | `/auth/login` | `{"email","password"}` | `200` `{"access_token","refresh_token","token_type","expires_in"}` | `400`, `401` invalid email or password |
| `POST` | `/auth/refresh` | `{"refresh_token"}` | `200` new token pair; the old refresh token stops working | `401` |
| `POST` | `/auth/logout` | `{"refresh_token"}` | `204`; the refresh token stops working | `400` |
| `GET` | `/auth/me` 🔒 | | `200` the caller's account | `401` |
| `GET` | `/admin/users` 🔒 admin | | `200` all users | `401`, `403` not an admin |

🔒 and every `/notes` route need `Authorization: Bearer <access_token>`;
missing, malformed, expired or wrongly signed tokens get `401`. Users only
see and change their own notes (`403` otherwise); admins may also read and
delete any note. To make an admin:
`UPDATE users SET role = 'admin' WHERE email = 'you@example.com';`

Refresh tokens last 7 days, are stored only as SHA-256 hashes and are
rotated on every refresh.

Passwords must be 8–72 characters and are stored as bcrypt (cost 12) hashes.
The access token is an HS256 JWT with `sub` (user ID), `role`, `iat` and
`exp` (15 minutes).

`title` is required (2–200 characters); `content` is optional (max 10,000);
`priority` is optional, one of `low`, `medium` (default) or `high`.

### Errors

Every error (400, 404, 500) has the same shape:

```json
{
  "code": "validation_failed",
  "message": "one or more fields are invalid",
  "details": { "title": "must be at least 2 characters" }
}
```

`details` lists one message per invalid field and is `{}` for other errors.
A panic in a handler returns the standard 500 body and the server keeps
running; `GET /panic` is a temporary route that proves this.

## Try it

```bash
B=http://localhost:8080/api/v1/notes
curl -i -X POST $B -H 'Content-Type: application/json' -d '{"title":"Learn Go","content":"goroutines"}'   # 201
curl -i -X POST $B -H 'Content-Type: application/json' -d '{"title":"Groceries","content":"milk"}'        # 201
curl -i $B                                    # 200, Groceries first (newest)
curl -i "$B?search=go"                        # 200, only "Learn Go"
curl -i "$B?search=';%20DROP%20TABLE%20notes;--"   # 200, [] and the table is untouched
curl -i $B/1                                  # 200
curl -i -X PUT $B/1 -H 'Content-Type: application/json' -d '{"title":"Learn Go well","content":"channels"}'  # 200
curl -i -X POST $B -H 'Content-Type: application/json' -d '{"content":"no title"}'  # 400
curl -i -X DELETE $B/1                        # 204
curl -i $B/1                                  # 404
```

Search is safe from SQL injection because the text is passed as a bound
parameter (`Where("title ILIKE ?", "%"+q+"%")`), never joined into the SQL.

## Observability

- **Logs:** structured [zap](https://github.com/uber-go/zap) logs, JSON when
  `APP_ENV=production` and human-readable in development, at `LOG_LEVEL`.
  Nothing uses `log` or `fmt.Print`.
- **Request IDs:** every response has an `X-Request-ID` header. A caller's ID
  is reused if it is short and plain (`[A-Za-z0-9._-]`, up to 64 characters),
  otherwise a new one is generated.
- **One log line per request** with `request_id`, `method`, `path`, `status`,
  `latency`, `client_ip` and, when logged in, `user_id`. 4xx are warnings and
  5xx errors. Headers and bodies are never logged, so tokens and passwords
  stay out of the logs. Error and panic logs carry the same `request_id`.
- **Health checks:**

  | Path | Meaning | Status |
  |---|---|---|
  | `GET /healthz` | the process is up (liveness) | always `200` |
  | `GET /readyz` | the database answers a ping (readiness) | `200`, or `503` when it is down |

- **Graceful shutdown:** the server is an explicit `http.Server` with
  timeouts. On Ctrl+C or `SIGTERM` it logs `shutting down`, stops accepting
  connections, waits up to 10 seconds for running requests, then logs
  `shutdown complete`. To see it, call the temporary `GET /slow` (5 seconds)
  and press Ctrl+C while it runs: the log shows `slow request finished`
  before `shutdown complete`. `internal/server/server_test.go` checks the
  same order automatically.

`GET /panic` and `GET /slow` are temporary test routes; remove them before
going to production.

## Testing

```bash
go test ./...                 # all tests (integration tests need TEST_DATABASE_URL)
go test -short ./...          # skip the PostgreSQL integration tests
go test -race -coverprofile=cover.out ./...   # race detector needs gcc (cgo)
go tool cover -func=cover.out | tail -1       # total coverage
go tool cover -html=cover.out -o cover.html   # open in a browser
```

| Layer | Package | How |
|---|---|---|
| Services | `internal/service` | table-driven tests with in-memory fakes (`internal/fake`), bcrypt at minimum cost so they run in well under a second |
| HTTP | `internal/handler` | `httptest` against the real router from `handler.NewRouter` (all middleware); success and failure cases for every endpoint |
| Middleware, config, errors | `internal/middleware`, `internal/config`, `pkg/response` | unit tests |
| Fakes | `internal/fake` | contract tests, so fakes behave like the GORM repositories |
| Repositories | `internal/repository` | integration tests against real PostgreSQL |

Integration tests run when `TEST_DATABASE_URL` is set and `-short` is not:

```bash
docker run --name notes-test-db -e POSTGRES_USER=notes -e POSTGRES_PASSWORD=notes \
  -e POSTGRES_DB=notes_test -p 5434:5432 -d postgres:16
TEST_DATABASE_URL='postgres://notes:notes@localhost:5434/notes_test?sslmode=disable' go test ./...
```

Coverage without a database is **82.9%** of statements; only `main`, the
database connection and the GORM repositories (covered by the integration
tests) are untested in that run.

## Postman

Import `postman/notes-api.postman_collection.json`. The `baseUrl` variable
defaults to `http://localhost:8080/api/v1`, and **Create note** saves the new
note's id into `noteId` for the requests that follow.

## Layout

```
cmd/api/main.go           config → database → repository → service → handler
internal/config           Config and Load() (.env via godotenv)
internal/database         GORM connection
internal/model            Note (GORM model)
internal/repository       GormNoteRepository (WithContext on every call)
internal/service          NoteService, rules and sentinel errors
internal/handler          Gin handlers, request/response DTOs
postman/                  Postman collection
```

## Security

- **SQL injection:** every query uses `?` placeholders. `?sort=` can only pick
  from a fixed allow-list, because `ORDER BY` cannot be parameterised.
  `internal/repository/note_test.go` proves a search for `' OR '1'='1` returns
  only the caller's own notes whose title contains that text; run it with
  `TEST_DATABASE_URL=<dsn> go test ./internal/repository/` (skipped otherwise).
- **CORS:** only the origins in `CORS_ALLOWED_ORIGINS` get CORS headers, with
  credentials allowed. Other origins get none, so browsers block them.
- **Rate limits (per client IP):** 100 requests per minute on all routes and
  5 per minute on `POST /auth/login`; over the limit returns `429`. Set
  `TRUSTED_PROXIES` when running behind a proxy so the real client IP is used.
- **Security headers on every response:** `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`,
  `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`,
  `Strict-Transport-Security`, `Cache-Control: no-store`.

### govulncheck

`govulncheck ./...` (run 2026-12-02) found one issue, **GO-2026-6859**
(HTTP/1 server crash from a `MaxBytesReader` header race in `net/http`), in
the Go 1.26.10 standard library. It is fixed in Go 1.26.11, so `go.mod` now
sets `toolchain go1.26.11`. After that change: **No vulnerabilities found.**
