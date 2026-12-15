package clock_test

import (
	"testing"
	"time"

	"app/clock"
	"app/tests"
)

func TestISOHasThreeMsDigits(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, 1, 1, 0, 0, 1, 500_000_000, time.UTC))

	if got, want := clock.ISO(client.Context()), "2026-01-01T00:00:01.500Z"; got != want {
		t.Errorf("ISO = %q, want %q", got, want)
	}
}

func TestISOIsUTCAndPadsTrailingZeros(t *testing.T) {
	jakarta := time.FixedZone("WIB", 7*3600)
	client := tests.New(t).TravelTo(time.Date(2026, 1, 1, 7, 0, 0, 0, jakarta))

	if got, want := clock.ISO(client.Context()), "2026-01-01T00:00:00.000Z"; got != want {
		t.Errorf("ISO = %q, want %q", got, want)
	}
}

func TestIsISOZ(t *testing.T) {
	for _, s := range []string{"2026-01-01T00:00:00Z", "2026-01-01T00:00:00.123Z", "2026-01-01T00:00:00.123456Z"} {
		if !clock.IsISOZ(s) {
			t.Errorf("IsISOZ(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"2026-01-01T00:00:00+07:00", "2026-01-01", "", "2026-01-01T00:00:00.Z", "x2026-01-01T00:00:00Z", "2026-01-01T00:00:00Zx", "2026-01-01T00:00:00Z\n"} {
		if clock.IsISOZ(s) {
			t.Errorf("IsISOZ(%q) = true, want false", s)
		}
	}
}
