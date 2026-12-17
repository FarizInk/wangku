// Package calendar labels the days and months the web pages show, as
// backend/src/views/home.tsx did. Days are YYYY-MM-DD and months YYYY-MM.
package calendar

import (
	"regexp"
	"strings"
	"time"
)

var monthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// IsMonth reports whether s is a month (YYYY-MM).
func IsMonth(s string) bool {
	return monthPattern.MatchString(s)
}

// DayLabel renders a day as "Thu, 5 Nov 2026"; anything else as it is.
func DayLabel(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}

	return t.Format("Mon, 2 Jan 2006")
}

// MonthLabel renders a month as "NOVEMBER 2026".
func MonthLabel(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}

	return strings.ToUpper(t.Format("January 2006"))
}

// ShiftMonth returns the month delta months after month.
func ShiftMonth(month string, delta int) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}

	return t.AddDate(0, delta, 0).Format("2006-01")
}

// MonthTitle renders a month as "November 2026"; anything else as it is.
func MonthTitle(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}

	return t.Format("January 2006")
}

// DayMonth renders a day as the passbook's "05.11"; anything else as it is.
func DayMonth(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}

	return t.Format("02.01")
}
