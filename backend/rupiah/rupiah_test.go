package rupiah

import "testing"

func TestFormat(t *testing.T) {
	for n, want := range map[int64]string{
		0:          "Rp 0",
		999:        "Rp 999",
		25000:      "Rp 25.000",
		7500000:    "Rp 7.500.000",
		-412500:    "-Rp 412.500",
		1234567890: "Rp 1.234.567.890",
	} {
		if got := Format(n); got != want {
			t.Errorf("Format(%d) = %q, want %q", n, got, want)
		}
	}
}
