#!/usr/bin/env bash
# Stops the ARTEX stack. Containers and networks are removed; volumes (database,
# keys, skills) are kept. Same compose files as artex-start.sh.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

COMPOSE=(docker compose -f docker-compose.yml)
if [ "$(uname -s)" = "Darwin" ]; then
  COMPOSE+=(-f docker-compose.desktop.yml)
fi

pidfile=runtime/update/updater.pid
if [ -f "$pidfile" ]; then
  kill "$(cat "$pidfile")" 2>/dev/null || true
  rm -f "$pidfile"
fi
"${COMPOSE[@]}" down
echo "ARTEX stopped. Data volumes were kept."
