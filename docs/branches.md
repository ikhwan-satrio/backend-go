# Perbandingan Branch `main` dan `rest`

Dokumen ini menjelaskan fungsi tiap branch, perbedaannya, dan cara memilih branch yang sesuai.

## Posisi Branch

| Branch | Commit terakhir | Fungsi utama |
| --- | --- | --- |
| `main` | `645b763` (`origin/main`) | Backend Go + frontend Inertia/React/Vite, termasuk SSR |
| `rest` | `a9130da` (`origin/rest`) | REST API Go saja, tanpa frontend, dengan cache Redis di `GET /api/auth/me` |

`rest` dibuat di atas `main`:

```text
main:  ... -> 971381d (inertia) -> 68757ba (render) -> 645b763 (turso)
                                                        |
rest:                                                   -> 5457d9e (change to rest) -> a9130da (add redis)
```

Saat dokumen ini dibuat, working tree berada di detached `HEAD` pada commit `a9130da` (sama dengan `rest`). Untuk mulai bekerja di branch: `git switch rest` atau `git switch main`.

## Matriks Fitur

| Fitur | `main` | `rest` |
| --- | --- | --- |
| REST API `/api/auth/*` | Ya | Ya |
| Health check `GET /health` | Ya | Ya |
| Auth register/login/logout/session | Ya | Ya |
| GitHub OAuth | Ya | Ya |
| Database PostgreSQL / Turso | Ya | Ya |
| Redis client di bootstrap | Ya | Ya |
| Cache Redis di `GET /api/auth/me` | Tidak | Ya (`users:<id>:me`, TTL 2 menit) |
| Web UI Inertia + React + Vite | Ya | Tidak |
| Server-side rendering (SSR) | Ya (opsional) | Tidak |
| Static asset `/build/*` dan halaman `/` | Ya | Tidak |
| CLI `dev` dan `frontend` | Ya | Tidak |
| Docker multi-stage dengan Bun | Ya | Tidak (Go-only) |
| Service SSR di Docker Compose | Ya | Tidak |
| Logout `GET /api/auth/logout` tanpa `FRONTEND_URL` | Halaman HTML | JSON |
| Logout `GET /api/auth/logout` dengan `FRONTEND_URL` | Redirect 303 | Redirect 303 |

## Fungsi yang Sama di Kedua Branch

- Auth lokal: `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/logout`.
- Auth GitHub: `GET /api/auth/oauth/github`, `GET /api/auth/oauth/github/callback`.
- User aktif: `GET /api/auth/me` dan `GET /api/auth/callback` (wajib session cookie).
- Session cookie dengan nama `SESSION_COOKIE_NAME`, durasi `SESSION_DURATION`, dan `IS_HTTPS` untuk cookie secure.
- Password hashing bcrypt dengan `PASSWORD_COST`.
- Database melalui GORM dengan `DB_DRIVER=postgres` atau `DB_DRIVER=turso`; migrasi tabel `User`, `Account`, `Session` lewat `migrate`.
- Redis opsional dengan helper cache generik di `internal/app/redis/redis.go` (`Set`, `Get`, `Update`, `Delete`, `DeletePattern`, `Exists`, `TTL`, `WithCache`).
- CLI dasar: `serve`, `serve --watch`/`-w`, `build`, `build -o`, dan `migrate`.
- Docker Compose dengan service `app`, `postgres`, dan profile `redis`.
- Deploy Render: web service + PostgreSQL, migrasi otomatis lewat `RUN_MIGRATIONS=true`.

## Detail Branch `main`

Branch ini adalah versi fullstack.

### Backend dan web

- `internal/app/router.go` punya `CreateRouter()` untuk API di `/api` dan `CreateWebRouter()` untuk halaman Inertia di `/`.
- `internal/app/bootstrap.go` membuat Vite manager, Inertia manager, memuat manifest build, dan mengaktifkan SSR jika `SSR_ENABLED=true`.
- Route tambahan: halaman `/` (`PageController.Home`), static `/build/*`, redirect `/favicon.ico` ke `/build/favicon.svg`.
- `GET /api/auth/me` langsung membaca database tanpa cache Redis.
- `GET /api/auth/logout` redirect ke `FRONTEND_URL` jika diisi; jika kosong menampilkan halaman HTML "Logged out successfully".

### Frontend

- React + Inertia di `resources/js/`, template root di `templates/`, asset publik di `public/`, build Vite di `vite.config.ts`.
- Perintah frontend: `frontend install`, `frontend dev`, `frontend build`, `frontend ssr`.
- `dev` menjalankan Vite dan backend watch sekaligus; tersedia `--backend-only` dan `--frontend-only`.
- `serve --dev` memakai Vite dev server; `serve` biasa memakai hasil build di `static/build`.
- SSR memakai `SSR_ENABLED`, `SSR_URL`, dan opsional `SSR_EMBEDDED` di Docker.

### CLI, Docker, dan deploy

- `build` membangun frontend (`bun run build:all`) lalu binary Go; gunakan `--skip-frontend` untuk binary saja.
- Dockerfile multi-stage: Bun untuk build frontend, Go untuk binary, Bun runtime untuk server + static.
- `docker-compose.yml` menambah service `ssr` dan `app` bergantung pada `ssr`.
- `render.yaml` menambahkan `SSR_ENABLED=true`, `SSR_EMBEDDED=true`, `SSR_URL`.
- Env tambahan khusus `main`: `APP_URL`, `ASSET_VERSION`, `SSR_ENABLED`, `SSR_URL`.
- Watch mode juga memantau file `.html` dan mengabaikan `node_modules`.

## Detail Branch `rest`

Branch ini khusus REST API untuk dipakai frontend terpisah, mobile, atau klien lain.

### Backend API

- Hanya `CreateRouter()`; API di-mount di `/api`, ditambah `GET /health`.
- Tidak ada route halaman, static asset, Inertia, atau SSR.
- `GET /api/auth/me` memakai cache Redis `WithCache` dengan key `users:<id>:me` dan TTL 2 menit. Cache miss mengambil user dari database lalu menyimpannya ke Redis.
- Implementasi `/me` saat ini membuat koneksi Redis langsung tanpa melihat flag `REDIS_ENABLED`. Pastikan Redis bisa dihubungi saat branch `rest` dipakai, karena kegagalan membaca cache dikembalikan sebagai error ke request.
- `GET /api/auth/logout` redirect ke `FRONTEND_URL` jika diisi; jika kosong mengembalikan JSON `{"message":"logout successful"}`.

### CLI, Docker, dan deploy

- Perintah: `serve`, `serve --watch`, `build`, `migrate`.
- `build` hanya membangun binary Go; tidak ada perintah `dev`/`frontend`.
- Dockerfile Go-only (image akhir Alpine), tanpa Bun/static.
- `docker-compose.yml` hanya service `app`, `postgres`, dan profile `redis`; tanpa `ssr`.
- `render.yaml` tanpa env SSR.
- Env khusus `rest` yang relevan: `FRONTEND_URL` untuk redirect logout/OAuth.

## Peta File yang Membedakan

| Area | `main` | `rest` |
| --- | --- | --- |
| `cmd/dev.go`, `cmd/frontend.go` | Ada | Tidak ada |
| `cmd/build.go` | Build frontend + backend, ada `--skip-frontend` | Build backend saja |
| `cmd/root.go` | Ada flag `serve --dev` | Tanpa `--dev` |
| `internal/app/bootstrap.go` | Setup Inertia, Vite, static, SSR | Hanya config, DB, Redis, server |
| `internal/app/router.go` | `CreateRouter` + `CreateWebRouter` | `CreateRouter` saja |
| `internal/app/controller/page.go` | Ada | Tidak ada |
| `internal/app/controller/auth.go` | Logout GET HTML, `/me` tanpa cache | Logout GET JSON, `/me` dengan cache Redis |
| `internal/config/config.go` | Ada `APP_URL`, `ASSET_VERSION`, `SSR_*` | Tanpa field tersebut |
| `resources/`, `templates/`, `public/`, `vite.config.ts`, `package.json`, `bun.lock`, `tsconfig.json` | Ada | Tidak ada |
| `Dockerfile`, `docker-compose.yml`, `docker-entrypoint.sh`, `render.yaml` | Mendukung frontend/SSR | Backend saja |
| `internal/app/database/*`, `internal/auth/*`, `internal/middleware/*`, `internal/dto/*`, `internal/httpx/*`, `internal/app/redis/redis.go` | Sama | Sama |

## Panduan Memilih Branch

- Pilih `main` jika aplikasi perlu menyajikan UI React via Inertia, SSR, atau development fullstack dalam satu repo.
- Pilih `rest` jika hanya perlu API JSON yang dikonsumsi frontend/aplikasi lain, dengan image Docker lebih kecil.
- Perbaikan backend bersama sebaiknya di-cherry-pick ke kedua branch agar tidak drift.
- Jangan merge `rest` ke `main` secara langsung tanpa rencana, karena perubahan `5457d9e` menghapus seluruh frontend dan konfigurasi Inertia/SSR dari `main`.
- `main` adalah leluhur `rest`; update dari `main` ke `rest` perlu memperhatikan apakah perubahan tersebut terkait frontend atau tidak.
