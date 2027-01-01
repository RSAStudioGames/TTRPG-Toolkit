#!/usr/bin/env sh
# Start PostgreSQL, rebuild the API and run the Vite development server.
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

API_PID=""

cleanup() {
	if [ -n "${API_PID}" ]; then
		kill "${API_PID}" 2>/dev/null || true
		wait "${API_PID}" 2>/dev/null || true
	fi
}
trap cleanup EXIT INT TERM

echo "==> Starting Postgres (docker compose -f docker-compose.db.yml)..."
if ! command -v docker >/dev/null 2>&1; then
	echo "docker is required for make dev." >&2
	exit 1
fi
docker compose -f docker-compose.db.yml up -d --wait --wait-timeout 60

echo "==> Building Go binary..."
go build -C backend -o ../ttrpg-toolkit ./cmd

echo "==> Starting API (./ttrpg-toolkit)..."
./ttrpg-toolkit &
API_PID=$!

# Fail fast if the binary exits immediately.
sleep 0.4
if ! kill -0 "${API_PID}" 2>/dev/null; then
	status=0
	wait "${API_PID}" 2>/dev/null || status=$?
	echo "API failed to start (exit ${status}). Check the log above (DB, port bind, etc.)." >&2
	API_PID=""
	exit 1
fi

if [ ! -d frontend/node_modules ]; then
	echo "==> Installing frontend deps..."
	npm ci --prefix frontend
fi

echo "==> Starting Vite HMR..."
cd frontend
# 130/143 = SIGINT/SIGTERM (Ctrl+C) — treat as clean exit for make.
npm run dev || {
	code=$?
	if [ "$code" -eq 130 ] || [ "$code" -eq 143 ]; then
		exit 0
	fi
	exit "$code"
}
