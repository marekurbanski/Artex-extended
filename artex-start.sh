#!/usr/bin/env bash
# Starts ARTEX with Docker: installs Docker if it is missing, builds the images
# from this checkout and brings the stack up. Safe to re-run.
# Data (Postgres volume, keys, skills) is kept; use artex-stop.sh to stop.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info() { printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok()   { printf '\033[32m[+]\033[0m %s\n' "$*"; }
die()  { printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

API_URL="http://127.0.0.1:8787"

# Starts scripts/artex-updater.sh in the background, once. It handles in-place
# updates requested from Administration -> Update.
start_updater() {
  local pidfile=runtime/update/updater.pid
  if [ -f "$pidfile" ] && kill -0 "$(cat "$pidfile")" 2>/dev/null; then
    ok "update helper already running"
    return
  fi
  nohup scripts/artex-updater.sh >>runtime/update/updater.log 2>&1 &
  echo $! > "$pidfile"
  ok "update helper started (log: runtime/update/updater.log)"
}

# ---- 1. Docker installed? ----------------------------------------------------
if ! command -v docker >/dev/null 2>&1; then
  info "Docker not found, installing"
  case "$(uname -s)" in
    Darwin)
      command -v brew >/dev/null 2>&1 || die "Homebrew missing. Install Docker Desktop from https://www.docker.com/products/docker-desktop/ and run this script again."
      brew install --cask docker
      ;;
    Linux)
      command -v curl >/dev/null 2>&1 || die "curl is required to install Docker"
      curl -fsSL https://get.docker.com | sudo sh
      ;;
    *) die "unsupported OS: $(uname -s)" ;;
  esac
fi

# ---- 2. Docker daemon running? -----------------------------------------------
if ! docker info >/dev/null 2>&1; then
  if [ "$(uname -s)" = "Darwin" ]; then
    info "starting Docker Desktop"
    open -a Docker || die "could not open Docker Desktop; start it manually"
  fi
  info "waiting for the Docker daemon"
  for _ in $(seq 1 60); do
    docker info >/dev/null 2>&1 && break
    sleep 5
  done
  docker info >/dev/null 2>&1 || die "Docker daemon is not running"
fi
ok "Docker is running"

# ---- 3. .env present? --------------------------------------------------------
[ -f .env ] || die ".env is missing. Copy .env.example to .env and set POSTGRES_PASSWORD and ARTEX_RUNNER_TOKEN."

# ---- 3b. Shared update folder (panel <-> scripts/artex-updater.sh) ----------
# Created before compose so Docker does not create it as root. 0777 because the
# panel process inside the container may not be the folder owner on Linux.
mkdir -p runtime/update/backups
chmod 0777 runtime/update

# ---- 4. Compose files: Docker Desktop (macOS) needs the desktop overlay ------
COMPOSE=(docker compose -f docker-compose.yml)
if [ "$(uname -s)" = "Darwin" ]; then
  COMPOSE+=(-f docker-compose.desktop.yml)
fi

# ---- 5. Build and start ------------------------------------------------------
info "building images and starting the stack"
"${COMPOSE[@]}" up -d --build

# ---- 6. Wait for the panel ---------------------------------------------------
info "waiting for the panel"
for _ in $(seq 1 60); do
  if curl -fsS -m 3 "$API_URL/api/health" >/dev/null 2>&1; then
    ok "ARTEX is up: $API_URL"
    start_updater
    exit 0
  fi
  sleep 2
done
die "panel did not become healthy; check: docker compose logs artex"
