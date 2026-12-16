// Package feature holds what the feature tests share beyond helpers: the
// golden-contract normaliser.
package feature

import (
	"fmt"
	"regexp"
	"sort"
)

// timestamp is the only shape a server timestamp may have in the API.
var timestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)

var (
	uuid  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// shape names what a generated value looks like, so a change of format (a
// token that is no longer 64 hex characters) still shows as a difference.
func shape(s string) string {
	switch {
	case uuid.MatchString(s):
		return "uuid"
	case hex64.MatchString(s):
		return "hex64"
	default:
		return fmt.Sprintf("len%d", len(s))
	}
}

// generatedKeys are the keys whose string values a server makes up: they
// differ between Bun and Go (and between runs) and are compared by position.
var generatedKeys = map[string]bool{"id": true, "token": true, "photoId": true}

// Normalizer rewrites one server's responses so they can be compared with
// another's. Each generated value becomes a placeholder numbered by its first
// appearance, with its shape (<id#2:uuid>), and every later occurrence of that
// value, under any key, becomes the same placeholder; serverTime becomes
// <timestamp> when it has the API's shape. Values the client sent (Client)
// are never rewritten, so client-owned transaction IDs and timestamps are
// compared verbatim.
//
// Use one Normalizer per server, fed the responses in scenario order.
type Normalizer struct {
	Client map[string]bool

	seen   map[string]string
	counts map[string]int
}

// NewNormalizer returns a normaliser that leaves the client's values alone.
func NewNormalizer(client map[string]bool) *Normalizer {
	return &Normalizer{Client: client, seen: map[string]string{}, counts: map[string]int{}}
}

// Normalize returns v (as decoded by encoding/json) with generated values
// replaced. Object keys are visited in sorted order so the numbering does not
// depend on the order either server wrote them in.
func (n *Normalizer) Normalize(v any) any {
	return n.walk("", v)
}

func (n *Normalizer) walk(key string, v any) any {
	switch v := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(v))
		for _, k := range keys {
			out[k] = n.walk(k, v[k])
		}

		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = n.walk(key, item)
		}

		return out
	case string:
		return n.str(key, v)
	default:
		return v
	}
}

func (n *Normalizer) str(key, s string) string {
	if p, ok := n.seen[s]; ok {
		return p
	}
	if key == "serverTime" && timestamp.MatchString(s) {
		return "<timestamp>"
	}
	if !generatedKeys[key] || n.Client[s] || s == "" {
		return s
	}
	n.counts[key]++
	p := fmt.Sprintf("<%s#%d:%s>", key, n.counts[key], shape(s))
	n.seen[s] = p

	return p
}
