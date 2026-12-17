package calendar

import "testing"

func TestDayLabel(t *testing.T) {
	for in, want := range map[string]string{
		"2026-11-05": "Thu, 5 Nov 2026",
		"2026-01-01": "Thu, 1 Jan 2026",
		"2027-02-28": "Sun, 28 Feb 2027",
		"2024-12-31": "Tue, 31 Dec 2024",
	} {
		if got := DayLabel(in); got != want {
			t.Errorf("DayLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMonthLabel(t *testing.T) {
	for in, want := range map[string]string{
		"2026-11": "NOVEMBER 2026",
		"2027-01": "JANUARY 2027",
		"2026-07": "JULY 2026",
	} {
		if got := MonthLabel(in); got != want {
			t.Errorf("MonthLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestShiftMonth(t *testing.T) {
	for _, c := range []struct {
		month string
		delta int
		want  string
	}{
		{"2026-11", -1, "2026-10"},
		{"2026-11", 1, "2026-12"},
		{"2026-12", 1, "2027-01"},
		{"2027-01", -1, "2026-12"},
		{"2026-03", -5, "2025-10"},
	} {
		if got := ShiftMonth(c.month, c.delta); got != c.want {
			t.Errorf("ShiftMonth(%q, %d) = %q, want %q", c.month, c.delta, got, c.want)
		}
	}
}

func TestIsMonth(t *testing.T) {
	for in, want := range map[string]bool{"2026-11": true, "2026-1": false, "": false, "2026-11-01": false, "abcd-ef": false, "2026-13": false, "2026-00": false} {
		if got := IsMonth(in); got != want {
			t.Errorf("IsMonth(%q) = %v", in, got)
		}
	}
}

func TestMonthTitle(t *testing.T) {
	for in, want := range map[string]string{"2026-11": "November 2026", "2027-01": "January 2027", "nope": "nope"} {
		if got := MonthTitle(in); got != want {
			t.Errorf("MonthTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDayMonth(t *testing.T) {
	for in, want := range map[string]string{"2026-11-05": "05.11", "2026-12-31": "31.12", "nope": "nope"} {
		if got := DayMonth(in); got != want {
			t.Errorf("DayMonth(%q) = %q, want %q", in, got, want)
		}
	}
}
