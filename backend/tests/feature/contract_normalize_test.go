package feature_test

import (
	"reflect"
	"testing"

	"app/tests/feature"
)

func TestNormalizerNumbersGeneratedValuesAndKeepsClientOnes(t *testing.T) {
	n := feature.NewNormalizer(map[string]bool{"tx-1": true})
	cat := "0b6f7e1c-2a3d-4c5e-9f00-112233445566"

	got := n.Normalize(map[string]any{
		"category":   map[string]any{"id": cat},
		"serverTime": "2026-12-16T01:02:03.004Z",
		"token":      "short",
		"transaction": map[string]any{
			"id": "tx-1", "kategori_id": cat, "updated_at": "2025-03-14T05:00:00Z",
		},
	})
	want := map[string]any{
		"category":   map[string]any{"id": "<id#1:uuid>"},
		"serverTime": "<timestamp>",
		"token":      "<token#1:len5>",
		"transaction": map[string]any{
			"id": "tx-1", "kategori_id": "<id#1:uuid>", "updated_at": "2025-03-14T05:00:00Z",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if got := n.Normalize(map[string]any{"serverTime": "2026-12-16 01:02:03"}); !reflect.DeepEqual(got, map[string]any{"serverTime": "2026-12-16 01:02:03"}) {
		t.Errorf("a malformed serverTime must stay visible, got %v", got)
	}
}
