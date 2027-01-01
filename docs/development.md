# Development Guide

## Architecture

```
Browser → Caddy (:5432) → Go Fiber (:8080) → embedded SvelteKit static + /api/*
```

- **Fiber** serves the embedded build and API. This is the only application process you compile.
- **Caddy** is the public entrypoint in Docker Compose (TLS-ready, reverse proxy). It does not replace the Go binary.

## Runtime

**Production / ship-parity:** only the Go binary. No Node HTTP server.

**UI HMR preview (local only):** `make dev` rebuilds the Go API, starts it on `TTRPG_SERVER_PORT`, and runs Vite in the same terminal (proxies `/api`). Open the Vite URL (usually `http://localhost:3030`). Ctrl+C stops both. Go source changes still need a restart (`make dev` again).

## Environment

Copy `.env.example` to `.env` at the repository root if missing. Both startup modes use this file. Exported variables take precedence.

- Set the Go bind address, port and upload directory with `TTRPG_SERVER_HOST`, `TTRPG_SERVER_PORT` and `TTRPG_UPLOAD_DIR`.
- Set the local API target with `TTRPG_API_HOST` and its Docker alias with `TTRPG_DOCKER_API_HOST`. Caddy listens on `CADDY_PORT` and Vite on `TTRPG_DEV_PORT`.
- Set database credentials and name with `POSTGRES_USER`, `POSTGRES_PASSWORD` and `POSTGRES_DB`. Existing volumes retain their original credentials.
- Local Go uses `TTRPG_DB_HOST` and `TTRPG_DB_PORT`. Compose connects internally using `TTRPG_DOCKER_DB_HOST` and `PGPORT`. Both use `TTRPG_DB_SSLMODE`. Remove any old `TTRPG_DATABASE_URL` unless you want to override the connection in both modes.
- Compose reads image versions from `.env`. Keep `GO_VERSION` compatible with `backend/go.mod`.

## Build (prep for testing)

```bash
go run -C tools ./build
```

Or `.\prep.ps1` / `./prep.sh`. This runs `npm ci`, compiles the frontend, embeds static assets, and builds `ttrpg-toolkit` at the repo root.

Restart the binary after rebuilding.

Manual equivalent: `go generate ./backend/ui/...` then `go build -C backend -o ttrpg-toolkit ./cmd`.

## Fast UI iteration

Use the running PostgreSQL service. If it is stopped, start it once with `docker compose up -d --wait postgres`.

```bash
make dev
```

The local API connects through `TTRPG_DB_HOST` and `TTRPG_DB_PORT` from `.env`. Starting and stopping the dev server leaves the containers running.

See [scripts/dev.sh](../scripts/dev.sh). For ship-parity UI checks (embedded static), use the prep tool above instead.

## Docker Compose

1. **frontend** stage: `npm run build`
2. **backend** stage: embed static, `go build` Fiber binary
3. **app** service: runs binary on `TTRPG_SERVER_PORT` (not published to host)
4. **caddy** service: `deploy/Caddyfile` → the configured API host and port

## Direct vs Caddy

| Mode | How |
|------|-----|
| Direct | Run `./ttrpg-toolkit` (repo root) → http://localhost:8080 |
| Caddy (local) | Binary on 8080 + `caddy run --envfile .env --config deploy/Caddyfile.local` → http://localhost:5432 |
| Caddy (Docker) | `docker compose up` → http://localhost:5432 |
