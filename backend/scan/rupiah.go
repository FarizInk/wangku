package scan

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	rpPrefix      = regexp.MustCompile(`(?i)^rp\.?\s*`)
	idrPrefix     = regexp.MustCompile(`(?i)^idr\.?\s*`)
	digitsOnly    = regexp.MustCompile(`^[\d.,]+$`)
	thousandsDots = regexp.MustCompile(`^\d{1,3}(\.\d{3})+$`)
)

// ParseRupiah reads an Indonesian-formatted amount ("Rp 29.395,-") as Bun's
// lib/rupiah.ts did: a run of dot-grouped thousands loses its dots, any other
// dot or comma is a decimal separator and the value is rounded. ok is false
// when s is not an amount.
func ParseRupiah(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	s = rpPrefix.ReplaceAllString(s, "")
	s = idrPrefix.ReplaceAllString(s, "")
	s = strings.TrimSpace(strings.TrimSuffix(s, ",-"))
	if s == "" || !digitsOnly.MatchString(s) {
		return 0, false
	}
	if thousandsDots.MatchString(s) {
		s = strings.ReplaceAll(s, ".", "")
	}
	// Like JS: only the first comma becomes a dot.
	n, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil {
		return 0, false
	}
	n = math.Floor(n + 0.5)
	if !safeInteger(n) {
		return 0, false
	}

	return int64(n), true
}

// maxSafeInteger is JavaScript's Number.MAX_SAFE_INTEGER, zod 4's int() bound.
const maxSafeInteger = 1<<53 - 1

func safeInteger(n float64) bool {
	return n == math.Trunc(n) && math.Abs(n) <= maxSafeInteger
}
