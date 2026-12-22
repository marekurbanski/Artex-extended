#!/usr/bin/env bash
# Host-side helper for in-place updates. artex-start.sh starts it in the background;
# it does nothing until the panel writes runtime/update/request.json
# (Administration -> Update -> "Install update").
#
# One update job, in order:
#   1. git pull --ff-only from the checkout's origin (must be marekurbanski/Artex-extended)
#   2. build the new image while the old panel keeps running
#   3. dump the database to runtime/update/backups/
#   4. stop the panel; a maintenance page takes port 8787 and shows progress
#   5. start the new panel on port 8786 and check /api/health
#   6. OK: stop the maintenance page, start the new panel on 8787
#      NOT OK: remove the new panel, restore the previous image on 8787, report an error
# Postgres, the runner and the rest of the stack keep running throughout.
set -uo pipefail
cd "$(cd "$(dirname "$0")/.." && pwd)"   # repo root

UPD="$PWD/runtime/update"
MAINT_DIR="$PWD/scripts/update-maintenance"
MAINT_NAME="artex-maintenance"
MAINT_IMAGE="python:3.12-slim"
PANEL_PORT=8787
CANDIDATE_PORT=8786
REPO_MARK="marekurbanski/Artex-extended"
TO=""

COMPOSE=(docker compose -f docker-compose.yml)
if [ "$(uname -s)" = "Darwin" ]; then
  COMPOSE+=(-f docker-compose.desktop.yml)
fi

mkdir -p "$UPD/backups"

now() { date -u +%Y-%m-%dT%H:%M:%SZ; }
log() { printf '%s %s\n' "$(now)" "$*"; }

# status.json is what the panel and the maintenance page show.
write_status() { # state step message [to]
  local tmp="$UPD/.status.tmp"
  printf '{"state":"%s","step":"%s","message":"%s","to":"%s","updated":"%s"}\n' \
    "$1" "$2" "$3" "${4:-}" "$(now)" > "$tmp" && mv "$tmp" "$UPD/status.json"
}

heartbeat() {
  printf '{"pid":%s,"ts":"%s"}\n' "$$" "$(now)" > "$UPD/.updater.tmp" && mv "$UPD/.updater.tmp" "$UPD/updater.json"
}

wait_health() { # port
  local i
  for i in $(seq 1 60); do
    curl -fsS -m 3 "http://127.0.0.1:$1/api/health" >/dev/null 2>&1 && return 0
    sleep 2
  done
  return 1
}

stop_maintenance() {
  docker rm -f "$MAINT_NAME" >/dev/null 2>&1 || true
}

start_maintenance() {
  stop_maintenance
  cp web/public/logo.svg "$MAINT_DIR/logo.svg" 2>/dev/null || true
  docker run -d --rm --name "$MAINT_NAME" \
    -p "127.0.0.1:${PANEL_PORT}:8080" \
    -v "$MAINT_DIR:/srv:ro" \
    -v "$UPD:/srv/update:ro" \
    "$MAINT_IMAGE" python -m http.server 8080 --directory /srv >/dev/null
}

# Start the panel from artex:local on a host port ($1).
start_panel() {
  ARTEX_PANEL_HOST_PORT="$1" "${COMPOSE[@]}" up -d --no-deps artex >/dev/null 2>&1
}

fail_job() { # message
  log "FAILED: $1"
  write_status error failed "$1" "$TO"
}

rollback() { # to
  write_status running rollback "Nowa wersja nie przeszła testu, przywracanie poprzedniej" "$1"
  "${COMPOSE[@]}" rm -sf artex >/dev/null 2>&1 || true
  stop_maintenance
  if docker image inspect artex:previous >/dev/null 2>&1; then
    docker tag artex:previous artex:local
    start_panel "$PANEL_PORT"
    if wait_health "$PANEL_PORT"; then
      write_status error rolled_back "Aktualizacja do $1 nie powiodła się; przywrócono poprzednią wersję. Szczegóły: runtime/update/updater.log" "$1"
      log "rolled back to previous image"
      return
    fi
  fi
  write_status error failed "Aktualizacja do $1 nie powiodła się i nie udało się przywrócić panelu. Uruchom ./artex-start.sh i sprawdź logi." "$1"
  log "rollback failed"
}

run_job() {
  local req="$UPD/request.taken.json"
  TO="$(sed -n 's/.*"to": *"\([^"]*\)".*/\1/p' "$req" | head -n 1)"
  TO="${TO#v}"
  case "$TO" in
    ""|*[!0-9A-Za-z.+-]*) TO=""; fail_job "invalid target version in request"; return ;;
  esac
  log "update to $TO requested"
  write_status running pull "Pobieranie nowej wersji z repozytorium" "$TO"

  local remote
  remote="$(git remote get-url origin 2>/dev/null || true)"
  case "$remote" in
    *"$REPO_MARK"*) ;;
    *) fail_job "origin is '$remote', expected $REPO_MARK. Fix: git remote set-url origin https://github.com/$REPO_MARK.git"; return ;;
  esac
  if ! git pull --ff-only --quiet >>"$UPD/updater.log" 2>&1; then
    fail_job "git pull --ff-only failed (local changes in the checkout?). Panel left running; see runtime/update/updater.log"
    return
  fi

  write_status running build "Budowanie nowego obrazu (panel nadal działa)" "$TO"
  local rev
  rev="$(git rev-parse --short HEAD 2>/dev/null || true)"
  if ! ARTEX_VERSION="$TO" ARTEX_REVISION="$rev" "${COMPOSE[@]}" build artex >>"$UPD/updater.log" 2>&1; then
    fail_job "build failed; panel left running; see runtime/update/updater.log"
    return
  fi
  # Keep the image we are about to replace, for rollback.
  if docker image inspect artex:local >/dev/null 2>&1; then
    docker tag artex:local artex:previous
  fi

  write_status running backup "Kopia bazy danych" "$TO"
  local ts
  ts="$(date -u +%Y%m%d-%H%M%S)"
  if ! "${COMPOSE[@]}" exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' 2>>"$UPD/updater.log" | gzip > "$UPD/backups/pre-update-$ts.sql.gz"; then
    fail_job "database backup failed; update not applied; panel left running"
    return
  fi

  write_status running maintenance "Przełączanie: panel jest chwilowo wyłączony" "$TO"
  "${COMPOSE[@]}" stop artex >/dev/null 2>&1 || true
  start_maintenance

  write_status running test "Uruchamianie nowej wersji w trybie testowym" "$TO"
  start_panel "$CANDIDATE_PORT"
  if wait_health "$CANDIDATE_PORT"; then
    log "candidate healthy on $CANDIDATE_PORT"
    write_status running switch "Nowa wersja działa poprawnie, przełączanie na port $PANEL_PORT" "$TO"
    "${COMPOSE[@]}" rm -sf artex >/dev/null 2>&1 || true
    stop_maintenance
    start_panel "$PANEL_PORT"
    if wait_health "$PANEL_PORT"; then
      write_status done done "Zainstalowano wersję $TO" "$TO"
      log "updated to $TO"
      return
    fi
    log "switch failed"
  else
    log "candidate failed the health check"
  fi
  rollback "$TO"
}

log "updater started (pid $$)"
mkdir -p "$UPD"
write_status idle idle "Brak aktualizacji"
while true; do
  heartbeat
  if [ -f "$UPD/request.json" ]; then
    mv "$UPD/request.json" "$UPD/request.taken.json"
    run_job
    rm -f "$UPD/request.taken.json"
  fi
  sleep 3
done
