# backend golang

Go REST API with chi, GORM (PostgreSQL or Turso/libSQL), optional Redis,
GitHub OAuth, and session authentication.

## Prerequisites

- Go 1.27+

## Setup

```sh
cp .env.example .env
go mod download
go run . migrate
go run . serve
```

The server listens on `APP_PORT` (default `3000`). Health check: `GET /health`.

## Commands

| Command | Description |
| --- | --- |
| `./backend-go serve` | Start the HTTP API server |
| `./backend-go serve --watch` (`-w`) | Rebuild/restart the server on Go changes |
| `./backend-go build` | Build the backend binary (default `bin/backend-go`) |
| `./backend-go build -o ./target/backend-go` | Custom binary output path |
| `./backend-go migrate` | Run GORM migrations |

Or run directly with `go run . <command>`.

## API endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Health check |
| `POST` | `/api/auth/register` | Register with `name`, `email`, `password` |
| `POST` | `/api/auth/login` | Login with `email`, `password` |
| `POST` | `/api/auth/logout` | Clear the session cookie |
| `GET` | `/api/auth/logout` | Clear session, redirect to `FRONTEND_URL` if set, else JSON |
| `GET` | `/api/auth/me` | Current user (requires session cookie) |
| `GET` | `/api/auth/callback` | Current user (requires session cookie) |
| `GET` | `/api/auth/oauth/github` | Start GitHub OAuth login |
| `GET` | `/api/auth/oauth/github/callback` | GitHub OAuth callback |

## Database (PostgreSQL or Turso/libSQL)

PostgreSQL is the default. To use a remote Turso/libSQL database instead:

```sh
DB_DRIVER=turso
TURSO_DATABASE_URL=libsql://<database>-<org>.turso.io
TURSO_AUTH_TOKEN=...
```

Create a token with `turso db tokens create <database>`. Migrations use the same
commands (`./backend-go migrate` or `RUN_MIGRATIONS=true` in Docker). The Turso
driver is pure Go, so `CGO_ENABLED=0` builds and the Docker image work unchanged.
PostgreSQL variables are ignored when `DB_DRIVER=turso`.

## Redis (optional)

Redis is disabled by default. Enable it with:

```sh
REDIS_ENABLED=true
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

When enabled, the app pings Redis at startup. If it is unreachable, the app logs
a warning and keeps running, so Redis can be used as an optional cache. The
client is available through `AppBootstrap.Redis()` (nil when disabled).

## Docker

```sh
cp .env.example .env
docker compose up -d --build
```

The image builds the Go binary only. Compose runs two services by default:

- `app`: Go API on `http://localhost:3000`, migrations on boot.
- `postgres`.

Redis is optional and not started by default. Enable it in `.env` and start the
`redis` profile:

```sh
REDIS_ENABLED=true
docker compose --profile redis up -d --build
```

If `REDIS_ENABLED=true` but Redis is not started, the app logs a warning and
continues. When `DB_DRIVER=turso` is set in `.env`, the bundled `postgres`
service is unused but is still started by Compose.

## Deploy to Render

The included `render.yaml` provisions a free Docker web service and a free
Postgres database in Singapore.

1. Push the repository to GitHub/GitLab.
2. In the Render Dashboard, choose **New → Blueprint** and select the repo.
3. Fill `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, and `GITHUB_REDIRECT_URL`
   when prompted. Use `https://<service>.onrender.com/api/auth/oauth/github/callback`.
4. Deploy.

Render notes:

- `PORT` is detected automatically; no `.env` file is needed.
- `RUN_MIGRATIONS=true` runs migrations on container start because
  `preDeployCommand` requires a paid plan.
- The database connection uses `DB_SSLMODE=require` and `fromDatabase` values.
- To use Turso instead of the managed Postgres, set `DB_DRIVER=turso`,
  `TURSO_DATABASE_URL`, and `TURSO_AUTH_TOKEN`, then remove the `databases` block.
- Redis is disabled. To use an external Redis, set `REDIS_ENABLED=true` and the
  `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, and `REDIS_DB` variables.
- Free web services sleep after inactivity; free Postgres expires after 30 days.

## Environment variables

Copy `.env.example` to `.env` and adjust the values. GitHub OAuth login requires
`GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, and `GITHUB_REDIRECT_URL` to be set.
Set `FRONTEND_URL` if `GET /api/auth/logout` should redirect to a frontend after
clearing the session.

## Project layout

```text
cmd/                  CLI commands (serve, build, migrate)
internal/app/         bootstrap, router, controllers, database, redis
internal/auth/        sessions and OAuth providers
internal/config/      environment configuration
docker-entrypoint.sh  Runs optional migrations before the app
render.yaml           Render Blueprint (Docker web service + Postgres)
```
