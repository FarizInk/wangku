package scan

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

// Prompt is backend/src/ai/nine-router.ts's SCAN_PROMPT, verbatim.
const Prompt = `You parse Indonesian receipts. Read the receipt photo and answer with ONLY valid JSON, no markdown: {"merchant":string|null,"tanggal":"YYYY-MM-DD"|null,"total":number|null,"metode_bayar":string|null,"items":[{"nama":string,"qty":number,"unit_price":number,"line_total":number|null}]}. total = the receipt TOTAL including discounts/VAT/rounding, in whole rupiah without thousand separators. items = [] when the receipt has no line items (QRIS/e-wallet/transfer receipts). metode_bayar examples: TUNAI/QRIS/GOPAY/DANA/DEBIT. Missing field → null. Never invent values.`

// timeout bounds one 9Router call, as Bun's AbortController did.
const timeout = 25 * time.Second

// Extractor reads a receipt photo into the AI's raw JSON object. Any error
// (or a nil object) counts as a failed read; Run retries once.
type Extractor interface {
	Extract(ctx context.Context, photo []byte, mime string) (map[string]any, error)
}

// NineRouter is the production Extractor: an OpenAI-compatible chat
// completion on 9Router, configured from the settings ai_base_url,
// ai_api_key and ai_model (read on every call, so admin edits apply at once).
type NineRouter struct{}

var errNotConfigured = errors.New("scan: AI settings are missing")

func (NineRouter) Extract(ctx context.Context, photo []byte, mime string) (map[string]any, error) {
	cfg, err := aiSettings(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.complete() {
		return nil, errNotConfigured
	}
	body := map[string]any{
		"model": cfg.model,
		"messages": []any{map[string]any{
			"role": "user",
			"content": []any{
				map[string]any{"type": "text", "text": Prompt},
				map[string]any{"type": "image_url", "image_url": map[string]any{
					"url": "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(photo),
				}},
			},
		}},
	}
	res, err := httpclient.Timeout(timeout).Token(cfg.apiKey).JSON(body).EnsureSuccessful().
		Post(ctx, strings.TrimSuffix(cfg.baseURL, "/")+"/chat/completions")
	if err != nil {
		return nil, err
	}
	reply, err := res.JSON[struct {
		Choices []struct {
			Message struct {
				Content any `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}]()
	if err != nil {
		return nil, err
	}
	if len(reply.Choices) == 0 {
		return nil, errors.New("scan: AI reply has no choices")
	}
	content, _ := reply.Choices[0].Message.Content.(string)

	return parseContent(content)
}

var (
	openingFence = regexp.MustCompile("(?m)^```(?:json)?\\s*")
	closingFence = regexp.MustCompile("(?m)```\\s*$")
)

// parseContent strips a markdown fence and parses the outermost {...}, as
// nine-router.ts did (each fence regex replaces its first match only).
func parseContent(content string) (map[string]any, error) {
	if content == "" {
		return nil, errors.New("scan: AI reply is empty")
	}
	s := replaceFirst(openingFence, content)
	s = strings.TrimSpace(replaceFirst(closingFence, s))
	first, last := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if first == -1 || last == -1 || last < first {
		return nil, errors.New("scan: AI reply has no JSON object")
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(s[first:last+1]), &raw); err != nil {
		return nil, err
	}

	return raw, nil
}

func replaceFirst(re *regexp.Regexp, s string) string {
	loc := re.FindStringIndex(s)
	if loc == nil {
		return s
	}

	return s[:loc[0]] + s[loc[1]:]
}

type settings struct{ baseURL, apiKey, model string }

func (s settings) complete() bool { return s.baseURL != "" && s.apiKey != "" && s.model != "" }

func aiSettings(ctx context.Context) (settings, error) {
	rows, err := model.Query[models.Setting]().WhereIn("key", []string{"ai_base_url", "ai_api_key", "ai_model"}).Get(ctx)
	if err != nil {
		return settings{}, err
	}
	var s settings
	for _, row := range rows {
		switch row.ID {
		case "ai_base_url":
			s.baseURL = row.Value
		case "ai_api_key":
			s.apiKey = row.Value
		case "ai_model":
			s.model = row.Value
		}
	}

	return s, nil
}
