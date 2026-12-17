package feature_test

// db:backup streams a consistent SQLite snapshot to stdout, so scripts/backup.sh
// can copy the database out of the distroless container (no sqlite3 inside).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDBBackupStreamsASnapshotOfTheDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wangku.sqlite")
	client := tests.OnDatabase(t, path)
	client.Command("migrate --force").AssertSuccessful()
	if err := model.Create(client.Context(), &models.Setting{ID: "apk_filename", Value: "wangku.apk"}); err != nil {
		t.Fatal(err)
	}

	res := client.Command("db:backup").AssertSuccessful()

	snapshot := filepath.Join(t.TempDir(), "backup.sqlite")
	if err := os.WriteFile(snapshot, []byte(res.Stdout), 0o600); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.Stdout, "SQLite format 3\x00") {
		t.Fatalf("db:backup output is not a SQLite database: %.32q", res.Stdout)
	}
	restored := tests.OnDatabase(t, snapshot)
	restored.AssertDatabaseHas("settings", map[string]any{"key": "apk_filename", "value": "wangku.apk"})
}
