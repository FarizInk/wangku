package scan_test

import (
	"encoding/json"
	"testing"

	"app/scan"
)

func decode(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}

	return m
}

func draftJSON(t *testing.T, d scan.Draft) string {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// Normalize mirrors the zod rawReceiptSchema of backend/src/services/scan.ts:
// every field falls back instead of failing the scan.
func TestNormalize(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{
			"good receipt",
			`{"merchant":"INDOMARET","tanggal":"2026-11-05","total":29395,"metode_bayar":"QRIS","items":[{"nama":"AQUA 600ML","qty":1,"unit_price":3500,"line_total":3500}]}`,
			`{"arah":"out","merchant":"INDOMARET","tanggal":"2026-11-05","total":29395,"metode_bayar":"QRIS","items":[{"nama":"AQUA 600ML","qty":1,"unit_price":3500,"line_total":3500}]}`,
		},
		{
			// fixes.test.ts F4: Indonesian-formatted strings are parsed.
			"rupiah strings",
			`{"merchant":"INDOMARET","tanggal":"2026-11-05","total":"29.395","metode_bayar":"QRIS","items":[{"nama":"Aqua","qty":"2","unit_price":"9.500","line_total":"19.000"}]}`,
			`{"arah":"out","merchant":"INDOMARET","tanggal":"2026-11-05","total":29395,"metode_bayar":"QRIS","items":[{"nama":"Aqua","qty":2,"unit_price":9500,"line_total":19000}]}`,
		},
		{
			// A QRIS receipt without line items is valid.
			"qris no items",
			`{"merchant":null,"tanggal":"2026-11-05","total":500000,"metode_bayar":"QRIS","items":[]}`,
			`{"arah":"out","merchant":null,"tanggal":"2026-11-05","total":500000,"metode_bayar":"QRIS","items":[]}`,
		},
		{
			"empty object",
			`{}`,
			`{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[]}`,
		},
		{
			"wrong types fall back to null",
			`{"merchant":5,"tanggal":true,"total":12.5,"metode_bayar":["x"],"items":"none","arah":"in","extra":1}`,
			`{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[]}`,
		},
		{
			"unparsable rupiah and unsafe integers are null",
			`{"total":"abc","items":[{"nama":"x","qty":1,"unit_price":9007199254740992,"line_total":""}]}`,
			`{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[{"nama":"x","qty":1,"unit_price":null,"line_total":null}]}`,
		},
		{
			"qty falls back to 1, decimal comma accepted",
			`{"items":[{"nama":"a","qty":0},{"nama":"b","qty":-2},{"nama":"c","qty":"abc"},{"nama":"d","qty":"1,5"},{"nama":"e"},{"nama":"f","qty":2.5}]}`,
			`{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[` +
				`{"nama":"a","qty":1,"unit_price":null,"line_total":null},` +
				`{"nama":"b","qty":1,"unit_price":null,"line_total":null},` +
				`{"nama":"c","qty":1,"unit_price":null,"line_total":null},` +
				`{"nama":"d","qty":1.5,"unit_price":null,"line_total":null},` +
				`{"nama":"e","qty":1,"unit_price":null,"line_total":null},` +
				`{"nama":"f","qty":2.5,"unit_price":null,"line_total":null}]}`,
		},
		{
			// One bad item (no nama) drops the whole list, as zod's .catch([]) did.
			"item without nama drops all items",
			`{"total":1000,"items":[{"nama":"ok","qty":1,"unit_price":1000,"line_total":1000},{"qty":1}]}`,
			`{"arah":"out","merchant":null,"tanggal":null,"total":1000,"metode_bayar":null,"items":[]}`,
		},
		{
			"non-object item drops all items",
			`{"items":[{"nama":"ok"},"x"]}`,
			`{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[]}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := draftJSON(t, scan.Normalize(decode(t, c.raw))); got != c.want {
				t.Errorf("Normalize =\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

func TestEmptyDraft(t *testing.T) {
	want := `{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[]}`
	if got := draftJSON(t, scan.EmptyDraft()); got != want {
		t.Errorf("EmptyDraft = %s, want %s", got, want)
	}
}
