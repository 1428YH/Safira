# Safira

A REST API for storing secrets (API keys, passwords, tokens) securely, encrypted at rest. Every access to a secret is written to an audit log.

## Stack

- **Go** (net/http, no framework) — module path `safira`, see `go.mod`
- **PostgreSQL** + [pgx/v5](https://github.com/jackc/pgx) (pooled connections via `pgxpool`)
- **JWT** ([golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt)) — auth, HS256, 24h token lifetime
- **Argon2id** ([alexedwards/argon2id](https://github.com/alexedwards/argon2id)) — password hashing
- **AES-256-GCM** (`crypto/aes`, `crypto/cipher` from the standard library) — encrypts secret values before they hit the database
- **goose** — database migration versioning
- **godotenv** — loads `.env`, used both as a library in the app and as a CLI tool (`go tool godotenv`) for migrations

## Architecture

```
cmd/api/              entry point: wires up config, DB pool, router, http.Server
internal/
  config/             reads .env → Config (DATABASE_URL, JWT_KEY, ENCRYPT_KEY)
  db/                  creates the pgxpool.Pool + healthcheck (Ping)
  router/              maps routes to handlers (plain net/http.ServeMux)
  handler/             HTTP layer: decode request → call service → respond
  middleware/          AuthMiddleware — validates JWT, puts userID in context
  service/             business logic (existence checks, calls crypto/auth)
  repository/          SQL queries via pgx, domain errors (ErrUserNotFound, etc.)
  model/               User / Secret / SecretResponse structs
  validator/           validates incoming DTOs (email, password length, empty fields)
  auth/                Argon2id hashing + JWT generation/parsing
  crypto/              AES-256-GCM Encrypt/Decrypt for secret values
  util/                generic DecodeJSON[T], a small leveled logger
migrations/            goose-format SQL migrations (-- +goose Up / Down)
```

Request flow: `handler` decodes and validates the JSON → `service` applies business rules (e.g. rejecting a duplicate key) → `repository` runs the SQL. Secret values are encrypted in `service.CreateSecret` before they reach `repository`, and decrypted in `service.GetSecretByKey` after being read back — the raw `[]byte` in the database never leaves the `crypto` package unencrypted.

## API

Base URL: `http://localhost:8080` (the default port from `cmd/api/main.go`; the `-port` flag only works when you run the binary directly, not through the Makefile).

| Method | Path | Auth | Request body | Response |
|---|---|---|---|---|
| GET | `/healthz` | — | — | `200 {"status":"OK"}` |
| POST | `/auth/register` | — | `{"email","password"}` | `201 {"id","email"}` / `409` if the email is taken / `400` on invalid input |
| POST | `/auth/login` | — | `{"email","password"}` | `200 {"token"}` / `401` on invalid credentials |
| POST | `/secrets/create` | Bearer JWT | `{"key","value"}` | `201 {"id","key"}` |
| GET | `/secrets/list` | Bearer JWT | — | `200 [{"id","key","created_at"}, ...]` |
| GET | `/secrets/get/{key}` | Bearer JWT | — | `200 {"key","value"}` (value decrypted) / `404` if the key doesn't exist |
| DELETE | `/secrets/delete/{key}` | Bearer JWT | — | `204` / `404` if the key doesn't exist |

Passwords must be 5–64 characters long (counted as UTF-8 runes); email is validated with `net/mail.ParseAddress`. JSON bodies are decoded strictly: unknown fields and extra trailing values are rejected (`util.DecodeJSON`).

Auth uses the `Authorization: Bearer <token>` header; the token comes from `/auth/login`.

### Example

```bash
# register
curl -X POST localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"hunter22"}'

# log in → get a token
TOKEN=$(curl -s -X POST localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"hunter22"}' | jq -r .token)

# create a secret
curl -X POST localhost:8080/secrets/create \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"key":"stripe_api_key","value":"sk_live_..."}'

# read it back decrypted
curl localhost:8080/secrets/get/stripe_api_key -H "Authorization: Bearer $TOKEN"
```

## Environment variables

Stored in `.env` (git-ignored, see `.gitignore`). Template: `.env.example`.

| Variable | Purpose |
|---|---|
| `DATABASE_URL` | Postgres connection string used by the app |
| `JWT_KEY` | secret used to sign JWTs (HS256) |
| `ENCRYPT_KEY` | AES key — must be **exactly** 16, 24 or 32 bytes (currently 32 → AES-256) |
| `GOOSE_DRIVER` | driver for goose (`postgres`) |
| `GOOSE_DBSTRING` | connection string for goose (usually the same as `DATABASE_URL`) |
| `GOOSE_MIGRATION_DIR` | migrations folder (`./migrations`) |

## Quick start

**Requirements**: Go 1.27+ (see `go.mod`), PostgreSQL 14+, the [goose](https://github.com/pressly/goose) CLI (installed automatically by `make install` if it's missing).

```bash
cp .env.example .env   # fill in your own values — especially JWT_KEY/ENCRYPT_KEY
make install           # go mod download + install goose if it's not on PATH
make db                # run migrations
make start              # build the binary and start the server
```

### Makefile commands

| Command | What it does |
|---|---|
| `make install` | download dependencies (`go mod download`) + install `goose` if it's not on `PATH` |
| `make build` | build the binary into `bin/safira` |
| `make run` | run the server with `go run`, no binary build |
| `make start` | build (`build`) and immediately run the binary |
| `make db` | apply all pending migrations (`goose up`) |
| `make db-down` | roll back the last migration (`goose down`) |
| `make test` | run tests (`go test ./...`) |
| `make clean` | remove `bin/` |

## Security

- User passwords are stored only as an Argon2id hash (`password_hash`); the field is hidden from JSON responses with `json:"-"`.
- Secret values are encrypted with AES-256-GCM before being written; the database holds `nonce || ciphertext`, and decryption only happens in the service layer on the owner's request.
- Every action on a secret (`create_secret`, `list_secrets`, `get_secret`, `delete_secret`) is written to `audit_logs` with `user_id`, `action`, `secret_key` (where applicable) and IP (`r.RemoteAddr`).
- `.env` with real keys should never be committed — use `.env.example` as a template and use different `JWT_KEY`/`ENCRYPT_KEY` values per environment.