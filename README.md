# fiber-auth-demo

Minimal **Fiber v2** + **GORM** + **PostgreSQL** demo: user registration, login, and JWT access/refresh tokens. The **access token** is validated from the **`Authorization: Bearer`** header only. The **refresh token** is exchanged via **`POST /api/refresh`** with the token in the **JSON body**. Three **html/template** pages use a small amount of inline JavaScript to call the JSON APIs.

## Prerequisites

- Go 1.22+ (module uses your toolchain; see `go.mod`)
- PostgreSQL 16 locally **or** Docker

## Configuration

Copy [`.env.example`](.env.example) to `.env` and adjust values. At minimum set `JWT_SECRET` (≥ 32 characters) and database settings.

## Run locally

1. Start PostgreSQL and create the database.
2. `cp .env.example .env` and set secrets.
3. Run the app:

```bash
go run ./cmd/app
```

Or:

```bash
go run cmd/app/main.go
```

4. Open `http://localhost:3000` (or your `PORT`).

Flow:

- **IT 02-1** (`/`): login form posts to **`POST /api/login`** (JSON); tokens are stored in `sessionStorage` and the browser navigates to `/dashboard`.
- **IT 02-2** (`/register`): username + password + confirm password (`type="password"`). The page calls **`POST /api/register`** (JSON); on **201 Created** the client navigates to `/`.
- **IT 02-3** (`/dashboard`): loads **`GET /api/me`** with **`Authorization: Bearer <access_token>`** to prove JWT validation.

## API snippets

**Register** — **201** on success; **400** validation / password mismatch; **409** duplicate user:

```bash
curl -s -w "\nHTTP %{http_code}\n" -X POST http://localhost:3000/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123","confirm_password":"secret123"}'
```

**Login** — **200** with token pair; **401** invalid credentials:

```bash
curl -s -X POST http://localhost:3000/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret"}'
```

**Protected profile** — access token in header:

```bash
curl -s http://localhost:3000/api/me \
  -H "Authorization: Bearer <access_token>"
```

**Refresh** — refresh token in JSON body; response includes a new pair:

```bash
curl -s -X POST http://localhost:3000/api/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

## Project layout

- [`cmd/app/main.go`](cmd/app/main.go) — composition root, routes, middleware
- [`internal/domain`](internal/domain) — entities and repository port
- [`internal/application/service`](internal/application/service) — auth use cases
- [`internal/ports`](internal/ports) — inbound `AuthService`, `TokenManager`
- [`internal/infrastructure`](internal/infrastructure) — GORM, handlers, JWT middleware
- [`templates/`](templates/) — HTML + `embed` FS for the Fiber view engine
