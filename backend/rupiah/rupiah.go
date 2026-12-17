// Package rupiah formats amounts the Indonesian way, as backend/src/lib/rupiah.ts does.
package rupiah

import (
	"strconv"
	"strings"
)

// Format renders n as "Rp 25.000" (dots group thousands, minus before "Rp").
func Format(n int64) string {
	sign := ""
	digits := strconv.FormatInt(n, 10)
	if n < 0 {
		sign, digits = "-", digits[1:]
	}
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}

	return sign + "Rp " + b.String()
}
