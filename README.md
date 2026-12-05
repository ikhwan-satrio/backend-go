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
| `./backend-go serve` | Start the HTTP server |
| `./backend-go serve --watch` (`-w`) | Rebuild/restart the server on Go changes |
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

During development, run `./backend-go dev`. Vite writes `static/hot`, so the Go
server serves assets directly from the Vite dev server (with HMR). The frontend
runs on port `5173` and the backend on `APP_PORT` (default `3000`).

## Build and run

```sh
./backend-go build                  # builds to bin/backend-go
./bin/backend-go serve

# custom output path
./backend-go build -o ./target/backend-go
./target/backend-go serve
```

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

## Docker

```sh
cp .env.example .env
docker compose up -d --build
```

The image builds the frontend with Bun and includes the client + SSR bundles.
To enable SSR inside the container, start the render server alongside the Go
process and set `SSR_ENABLED=true`:

```sh
docker exec -d backend-go-app bun static/ssr/ssr.js
docker compose up -d --force-recreate
```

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
```
