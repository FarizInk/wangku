#!/usr/bin/env bash
# Restore a Wangku backup made by scripts/backup.sh into the production
# container's /data volume (backend-go/compose.prod.yaml).
#
#   scripts/restore.sh backup/wangku-<stamp>.sqlite [backup/uploads-<stamp>.tar.gz]
#
# First the live database is snapshotted with the app's db:backup command
# into BACKUP_DIR (default backup/, path printed), so a wrong restore can be
# undone; SKIP_SNAPSHOT=1 restores without one (e.g. when the app cannot
# start). The app is then stopped for the copy and started again afterwards.
# Files go in owned by the image's nonroot user (65532) so the app can write
# them.
#
# Together with wangku.sqlite the script writes EMPTY wangku.sqlite-wal and
# wangku.sqlite-shm. A -wal left over from the old database (crash, or a stop
# that outlived the grace period) would otherwise be replayed onto the
# restored file the next time SQLite opens it — its frames belong to the old
# database, so the result is silently corrupted. An empty WAL means "nothing
# to replay".
set -euo pipefail

snapshot="${1:?usage: scripts/restore.sh <wangku-*.sqlite> [uploads-*.tar.gz]}"
uploads="${2:-}"
REPO="$(cd "$(dirname "$0")/.." && pwd)"
BACKUP_DIR="${BACKUP_DIR:-$REPO/backup}"
COMPOSE_FILE="${COMPOSE_FILE:-$REPO/backend-go/compose.prod.yaml}"
compose() { docker compose -f "$COMPOSE_FILE" "$@"; }

head -c 16 "$snapshot" | grep -q "SQLite format 3" || { echo "$snapshot is not a SQLite database" >&2; exit 1; }

staging="$(mktemp -d)"
trap 'rm -rf "$staging"' EXIT
cp "$snapshot" "$staging/wangku.sqlite"
: > "$staging/wangku.sqlite-wal"
: > "$staging/wangku.sqlite-shm"
entries=(wangku.sqlite wangku.sqlite-wal wangku.sqlite-shm)
if [ -n "$uploads" ]; then
  tar -xzf "$uploads" -C "$staging"
  [ -d "$staging/uploads" ] || { echo "$uploads has no uploads/ folder" >&2; exit 1; }
  entries+=(uploads)
fi

if tar --version 2>/dev/null | grep -q "GNU tar"; then
  owner=(--owner=65532 --group=65532 --numeric-owner)
else
  owner=(--uid 65532 --gid 65532 --no-xattrs) # bsdtar (macOS)
fi

if [ -z "${SKIP_SNAPSHOT:-}" ]; then
  mkdir -p "$BACKUP_DIR"
  before="$BACKUP_DIR/wangku-before-restore-$(date +%F-%H%M%S).sqlite"
  if ! compose exec -T app /app/wangku db:backup > "$before.part"; then
    rm -f "$before.part"
    echo "Could not snapshot the live database (is the app running?). Nothing was changed." >&2
    echo "Rerun with SKIP_SNAPSHOT=1 to restore without a snapshot." >&2
    exit 1
  fi
  mv "$before.part" "$before"
  echo "Live database saved to $before"
fi

compose stop app
trap 'echo "Restore FAILED: the app is STOPPED and /data may be half-written. Fix the cause and rerun, or put the old data back: SKIP_SNAPSHOT=1 scripts/restore.sh ${before:-<snapshot>}" >&2' ERR
tar "${owner[@]}" -C "$staging" -cf - "${entries[@]}" | compose cp -a - app:/data
compose start app
trap - ERR

echo "Restored $snapshot${uploads:+ + $uploads}"
