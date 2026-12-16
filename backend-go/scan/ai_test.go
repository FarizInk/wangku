package scan_test

import (
	"encoding/base64"
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/scan"
	"app/tests"
)

func configureAI(t *testing.T, client *laraveltest.Client, baseURL string) {
	t.Helper()
	for key, value := range map[string]string{"ai_base_url": baseURL, "ai_api_key": "sk-test", "ai_model": "vision-test"} {
		if err := model.Create(client.Context(), &models.Setting{ID: key, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
}

func completion(content any) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}})
}

const receipt = `{"merchant":"INDOMARET","tanggal":"2026-11-05","total":29395,"metode_bayar":"QRIS","items":[]}`

func TestNineRouterSendsPromptAndPhoto(t *testing.T) {
	client := tests.New(t)
	configureAI(t, client, "https://9router.example/v1/")
	fake := httpclienttest.New(client).Respond("9router.example/*", completion(receipt)).PreventStrayRequests()

	got, err := scan.NineRouter{}.Extract(client.Context(), []byte("fake-jpeg-bytes"), "image/png")
	if err != nil || got["merchant"] != "INDOMARET" || got["total"] != float64(29395) {
		t.Fatalf("Extract = %v, %v", got, err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		type part struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			ImageURL struct {
				URL string `json:"url"`
			} `json:"image_url"`
		}
		body, err := req.JSON[struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content []part `json:"content"`
			} `json:"messages"`
		}]()
		if err != nil || len(body.Messages) != 1 || len(body.Messages[0].Content) != 2 {
			return false
		}
		msg := body.Messages[0]
		return req.Method == http.MethodPost &&
			req.URL == "https://9router.example/v1/chat/completions" &&
			req.HasHeader("Authorization", "Bearer sk-test") &&
			body.Model == "vision-test" && msg.Role == "user" &&
			msg.Content[0].Type == "text" && msg.Content[0].Text == scan.Prompt &&
			msg.Content[1].Type == "image_url" &&
			msg.Content[1].ImageURL.URL == "data:image/png;base64,"+base64.StdEncoding.EncodeToString([]byte("fake-jpeg-bytes"))
	})
}

func TestNineRouterPromptIsBunsVerbatim(t *testing.T) {
	want := `You parse Indonesian receipts. Read the receipt photo and answer with ONLY valid JSON, no markdown: {"merchant":string|null,"tanggal":"YYYY-MM-DD"|null,"total":number|null,"metode_bayar":string|null,"items":[{"nama":string,"qty":number,"unit_price":number,"line_total":number|null}]}. total = the receipt TOTAL including discounts/VAT/rounding, in whole rupiah without thousand separators. items = [] when the receipt has no line items (QRIS/e-wallet/transfer receipts). metode_bayar examples: TUNAI/QRIS/GOPAY/DANA/DEBIT. Missing field → null. Never invent values.`
	if scan.Prompt != want {
		t.Errorf("Prompt =\n%s\nwant\n%s", scan.Prompt, want)
	}
}

func TestNineRouterParsesFencedAndChattyContent(t *testing.T) {
	cases := map[string]string{
		"fenced json":      "```json\n" + receipt + "\n```",
		"fenced plain":     "```\n" + receipt + "\n```  ",
		"text around JSON": "Here you go: " + receipt + " hope it helps",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			configureAI(t, client, "https://9router.example/v1")
			httpclienttest.New(client).Respond("*", completion(content))

			got, err := scan.NineRouter{}.Extract(client.Context(), []byte{1}, "image/jpeg")
			if err != nil || got["merchant"] != "INDOMARET" {
				t.Errorf("Extract = %v, %v", got, err)
			}
		})
	}
}

func TestNineRouterFailuresAreErrors(t *testing.T) {
	cases := map[string]httpclienttest.Answer{
		"status 500":         completion(receipt).WithStatus(500),
		"no choices":         httpclienttest.JSON(map[string]any{"choices": []any{}}),
		"empty content":      completion(""),
		"non-string content": completion(42),
		"no braces":          completion("sorry, I cannot read this"),
		"broken JSON":        completion(`{"merchant": }`),
		"not JSON body":      httpclienttest.Text("<html>"),
		"connection failed":  httpclienttest.FailedConnection(),
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			configureAI(t, client, "https://9router.example/v1")
			httpclienttest.New(client).Respond("*", answer)

			if got, err := (scan.NineRouter{}).Extract(client.Context(), []byte{1}, "image/jpeg"); err == nil {
				t.Errorf("Extract = %v, want an error", got)
			}
		})
	}
}

func TestNineRouterWithoutSettingsSendsNothing(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client)

	if _, err := (scan.NineRouter{}).Extract(client.Context(), []byte{1}, "image/jpeg"); err == nil {
		t.Error("Extract without settings succeeded")
	}
	fake.AssertNothingSent()
}
