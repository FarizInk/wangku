package commands

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// DBBackup writes a consistent snapshot of the database to stdout. The
// distroless image has no sqlite3, so scripts/backup.sh runs this through
// `docker compose exec` and redirects the stream to a file on the host.
type DBBackup struct{}

func (*DBBackup) Name() string        { return "db:backup" }
func (*DBBackup) Description() string { return "Write a snapshot of the SQLite database to stdout" }

func (*DBBackup) Run(ctx context.Context, c *console.Console) error {
	dir, err := os.MkdirTemp("", "wangku-backup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// VACUUM INTO reads one transaction, so it is safe while the server writes (WAL).
	snapshot := filepath.Join(dir, "wangku.sqlite")
	if _, err := db.Exec(ctx, "VACUUM INTO ?", snapshot); err != nil {
		return err
	}
	f, err := os.Open(snapshot)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(c.Stdout(), f)

	return err
}
