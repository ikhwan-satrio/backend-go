# backend golang

Go backend with chi, GORM/Postgres, GitHub OAuth, session auth, and an
Inertia.js + React frontend built with Vite. The CLI can run the backend and
frontend together, build both bundles, and start the SSR render server.

## Prerequisites

- Go 1.27+
- [Bun](https://bun.sh) (frontend package manager)

## Setup

```sh
cp .env.example .env
bun install            # or: ./backend-go frontend install
```

## Commands

| Command | Description |
| --- | --- |
| `./backend-go serve` | Start the HTTP server using the built frontend assets |
| `./backend-go serve --watch` (`-w`) | Rebuild/restart the server on Go changes |
| `./backend-go serve --dev` | Serve assets from the Vite dev server |
| `./backend-go dev` | Run the frontend dev server and backend watch server together |
| `./backend-go dev --backend-only` | Only run the backend watch server |
| `./backend-go dev --frontend-only` | Only run the Vite dev server |
| `./backend-go frontend install` | Install frontend dependencies with Bun |
| `./backend-go frontend dev` | Start the Vite dev server |
| `./backend-go frontend build` | Build the client and SSR bundles |
| `./backend-go frontend ssr` | Start the Inertia SSR render server |
| `./backend-go build` | Build frontend bundles + backend binary |
| `./backend-go build --skip-frontend` | Build the backend binary only |
| `./backend-go build -o ./target/backend-go` | Custom binary output path |
| `./backend-go migrate` | Run GORM migrations |

`serve` always uses the built bundle in `static/build`; any stale `static/hot`
file is removed on startup and the server exits early if the build is missing.
Run `./backend-go build` (or `bun run build`) before `serve`.

During development, run `./backend-go dev`. It starts Vite and the backend with
`serve --dev`, so assets are loaded from the Vite dev server (with HMR). The
frontend runs on port `5173` and the backend on `APP_PORT` (default `3000`).

## Build and run

```sh
./backend-go build                  # builds to bin/backend-go
./bin/backend-go serve

# custom output path
./backend-go build -o ./target/backend-go
./target/backend-go serve
```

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

## Server-side rendering (SSR)

Build the client and SSR bundles first:

```sh
bun run build:all      # or: ./backend-go frontend build
```

Start the SSR render server (port `13714`) in a separate terminal:

```sh
bun run ssr            # or: ./backend-go frontend ssr
```

Then enable SSR for the Go server:

```sh
SSR_ENABLED=true ./bin/backend-go serve
```

`SSR_URL` defaults to `http://127.0.0.1:13714/render`. When SSR is enabled, the
Go server renders pages through the Node/Bun SSR server and hydrates them in the
browser. If the SSR server is unreachable, rendering fails; start it before the
Go server.

For a single container, set `SSR_EMBEDDED=true`: the Docker entrypoint starts
the SSR server, waits until it is ready, then starts the Go server.

## Docker

```sh
cp .env.example .env
docker compose up -d --build
```

The multi-stage image builds the frontend with Bun and includes the client + SSR
bundles. Compose runs three services by default:

- `app`: Go server on `http://localhost:3000`, built assets, migrations on boot.
- `ssr`: Bun SSR render server, reachable internally at `http://ssr:13714/render`.
- `postgres`.

`SSR_ENABLED=true` and `SSR_URL=http://ssr:13714/render` are set for the app in
`docker-compose.yml`, so SSR is enabled by default.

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

- `PORT` and `RENDER_EXTERNAL_URL` are detected automatically; no `.env` file is
  needed.
- `SSR_EMBEDDED=true` runs the SSR server inside the Docker web service, which is
  free-plan friendly (no separate private service).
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
Set `SSR_ENABLED=true` and `SSR_URL` to enable server-side rendering.

## Project layout

```text
cmd/                  CLI commands (serve, dev, build, migrate, frontend)
internal/app/         bootstrap, router, controllers, database
internal/auth/        sessions and OAuth providers
internal/config/      environment configuration
resources/js/         React entry points and pages
resources/css/        application styles
templates/            embedded Inertia root template
static/build/         built client assets (generated)
static/ssr/           built SSR bundle (generated)
vite.config.ts        Vite client + SSR configuration
docker-entrypoint.sh  Runs migrations and optional embedded SSR before the app
render.yaml           Render Blueprint (Docker web service + Postgres)
```
