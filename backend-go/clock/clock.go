// Package clock formats the timestamps Wangku writes and recognises the ones
// clients send.
package clock

import (
	"context"
	"regexp"

	"go.laravel.com/date"
)

// Layout is the format Bun's Date.toISOString produced: UTC, exactly three
// millisecond digits.
const Layout = "2006-01-02T15:04:05.000Z"

// ISOZPattern matches the client timestamps Wangku accepts: UTC, optional
// fraction.
var ISOZPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`)

// ISO returns the application's current time as YYYY-MM-DDTHH:mm:ss.sssZ.
// Always read the time through it so tests can travel in time.
func ISO(ctx context.Context) string {
	return date.Now(ctx).UTC().Format(Layout)
}

// IsISOZ reports whether s is an accepted client timestamp. Clients' values
// are stored exactly as received, so this only validates, never reformats.
func IsISOZ(s string) bool {
	return ISOZPattern.MatchString(s)
}
