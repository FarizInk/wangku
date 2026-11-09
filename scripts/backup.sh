#!/usr/bin/env bash
# Backup Wangku: SQLite (snapshot aman via .backup) + folder uploads (tanpa foto temp).
# Pasang di cron, misal tiap jam 3 pagi:
#   0 3 * * * /path/ke/repo/scripts/backup.sh
set -euo pipefail

REPO="$(cd "$(dirname "$0")/.." && pwd)"
DATA_DIR="${DATA_DIR:-$REPO/backend/data}"
BACKUP_DIR="${BACKUP_DIR:-$REPO/backend/backup}"
STAMP="$(date +%F-%H%M)"

mkdir -p "$BACKUP_DIR"

# 1) SQLite — pakai .backup (checkpoint WAL, aman saat server jalan)
sqlite3 "$DATA_DIR/wangku.sqlite" ".backup '$BACKUP_DIR/wangku-$STAMP.sqlite'"

# 2) uploads — kecuali foto temp (nama file <uuid>.<ext>); APK ikut
if [ -d "$DATA_DIR/uploads" ]; then
  tar -czf "$BACKUP_DIR/uploads-$STAMP.tar.gz" -C "$DATA_DIR" uploads
fi

echo "Backup selesai: $BACKUP_DIR/wangku-$STAMP.sqlite + uploads-$STAMP.tar.gz"

# Hapus backup lebih tua dari 14 hari
find "$BACKUP_DIR" -name "wangku-*.sqlite" -mtime +14 -delete 2>/dev/null || true
find "$BACKUP_DIR" -name "uploads-*.tar.gz" -mtime +14 -delete 2>/dev/null || true
