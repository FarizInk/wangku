#!/usr/bin/env bash
# Back up Wangku: a consistent SQLite snapshot + the uploads folder (receipt
# photos and the APK).
#
# Production (default): the data lives in the `wangku-data` Docker volume of
# backend-go/compose.prod.yaml, mounted at /data. The distroless image has no
# shell or sqlite3, so the snapshot comes from the app's own `db:backup`
# command (VACUUM INTO, safe while the server runs) and the uploads are
# copied out with `docker compose cp`.
#
# Without Docker: set DATA_DIR to a host data directory (wangku.sqlite +
# uploads/); the snapshot then uses the host's sqlite3 `.backup`.
#
# Run from cron, e.g. every day at 03:00:
#   0 3 * * * /path/to/repo/scripts/backup.sh >> /var/log/wangku-backup.log 2>&1
set -euo pipefail

REPO="$(cd "$(dirname "$0")/.." && pwd)"
BACKUP_DIR="${BACKUP_DIR:-$REPO/backup}"
COMPOSE_FILE="${COMPOSE_FILE:-$REPO/backend-go/compose.prod.yaml}"
STAMP="$(date +%F-%H%M)"
DB_OUT="$BACKUP_DIR/wangku-$STAMP.sqlite"
UPLOADS_OUT="$BACKUP_DIR/uploads-$STAMP.tar.gz"

mkdir -p "$BACKUP_DIR"

if [ -n "${DATA_DIR:-}" ]; then
  sqlite3 "$DATA_DIR/wangku.sqlite" ".backup '$DB_OUT'"
  if [ -d "$DATA_DIR/uploads" ]; then
    tar -czf "$UPLOADS_OUT" -C "$DATA_DIR" uploads
  fi
else
  compose() { docker compose -f "$COMPOSE_FILE" "$@"; }

  staging="$(mktemp -d)"
  trap 'rm -rf "$staging" "$DB_OUT.part"' EXIT

  compose exec -T app /app/wangku db:backup > "$DB_OUT.part"
  mv "$DB_OUT.part" "$DB_OUT"

  # A fresh install has no uploads/ yet: skip only that, fail on anything else.
  if ! compose cp app:/data/uploads "$staging/uploads" 2> "$staging/cp.err"; then
    if grep -q "Could not find the file" "$staging/cp.err"; then
      echo "No uploads folder yet; skipping uploads."
    else
      cat "$staging/cp.err" >&2
      exit 1
    fi
  else
    tar -czf "$UPLOADS_OUT" -C "$staging" uploads
  fi
fi

echo "Backup done: $DB_OUT$([ -f "$UPLOADS_OUT" ] && echo " + $UPLOADS_OUT")"

# Keep 14 days.
find "$BACKUP_DIR" -name "wangku-*.sqlite" -mtime +14 -delete 2>/dev/null || true
find "$BACKUP_DIR" -name "uploads-*.tar.gz" -mtime +14 -delete 2>/dev/null || true
