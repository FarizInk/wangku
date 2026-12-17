#!/usr/bin/env bash
# Restore a Wangku backup made by scripts/backup.sh into the production
# container's /data volume (backend-go/compose.prod.yaml).
#
#   scripts/restore.sh backup/wangku-<stamp>.sqlite [backup/uploads-<stamp>.tar.gz]
#
# The app is stopped for the copy and started again afterwards. Files go in
# owned by the image's nonroot user (65532) so the app can write them.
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

compose stop app
tar "${owner[@]}" -C "$staging" -cf - "${entries[@]}" | compose cp -a - app:/data
compose start app

echo "Restored $snapshot${uploads:+ + $uploads}"
