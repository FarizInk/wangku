package scan_test

import (
	"testing"

	"app/scan"
)

// Port of backend/tests/rupiah.test.ts, plus the edges lib/rupiah.ts handles.
func TestParseRupiah(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"29.395", 29395, true},
		{"1.500.000", 1500000, true},
		{"Rp 50.000", 50000, true},
		{"29.395,-", 29395, true},
		{"19.99", 20, true}, // a decimal, not 1999
		{"12500", 12500, true},
		{"abc", 0, false},
		{"", 0, false},
		{"   ", 0, false},
		{"Rp. 9.500", 9500, true},
		{"rp9.500", 9500, true},
		{"IDR 12.000", 12000, true},
		{"idr. 1.000", 1000, true},
		{"  7.000  ", 7000, true},
		{"1,5", 2, true},
		{"2,4", 2, true},
		{"12.5", 13, true},
		{"1,234,567", 0, false},
		{"1.5.0", 0, false},
		{".", 0, false},
		{",-", 0, false},
		{"007", 7, true},
		{"-5", 0, false},
		{"5 000", 0, false},
	}
	for _, c := range cases {
		got, ok := scan.ParseRupiah(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseRupiah(%q) = %d, %v; want %d, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
