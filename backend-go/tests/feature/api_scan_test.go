package feature_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/models"
	"app/scan"
	"app/services"
	"app/tests"
)

// fakeAI stands in for 9Router: answer gets the call number (from 1). With
// hang set, every call waits for its context to end, as a 9Router that
// never answers.
type fakeAI struct {
	calls  int
	answer func(call int) (map[string]any, error)
	hang   bool
}

func (f *fakeAI) Extract(ctx context.Context, photo []byte, mime string) (map[string]any, error) {
	f.calls++
	if f.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	return f.answer(f.calls)
}

// shortAttempts makes each AI attempt time out after d for one test.
func shortAttempts(t *testing.T, d time.Duration) {
	t.Helper()
	prev := scan.AttemptTimeout
	scan.AttemptTimeout = d
	t.Cleanup(func() { scan.AttemptTimeout = prev })
}

func goodReceipt() map[string]any {
	return map[string]any{
		"merchant": "INDOMARET", "tanggal": "2026-11-05", "total": float64(29395), "metode_bayar": "QRIS",
		"items": []any{map[string]any{"nama": "AQUA 600ML", "qty": float64(1), "unit_price": float64(3500), "line_total": float64(3500)}},
	}
}

const goodDraft = `{"arah":"out","merchant":"INDOMARET","tanggal":"2026-11-05","total":29395,"metode_bayar":"QRIS",` +
	`"items":[{"nama":"AQUA 600ML","qty":1,"unit_price":3500,"line_total":3500}]}`

const emptyDraft = `{"arah":"out","merchant":null,"tanggal":null,"total":null,"metode_bayar":null,"items":[]}`

// scanClient is a client with the AI settings stored and 9Router replaced by
// a fake that reads the good receipt.
func scanClient(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, *fakeAI) {
	t.Helper()
	client := tests.New(t, with...)
	storeAISettings(t, client)
	ai := &fakeAI{answer: func(int) (map[string]any, error) { return goodReceipt(), nil }}
	services.From(client.Context()).AI = ai

	return client, ai
}

func storeAISettings(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	for key, value := range map[string]string{"ai_base_url": "https://x.example/v1", "ai_api_key": "sk-test", "ai_model": "vision-test"} {
		if err := model.Create(client.Context(), &models.Setting{ID: key, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
}

type scanned struct {
	Draft    map[string]any `json:"draft"`
	PhotoID  string         `json:"photoId"`
	Warnings []string       `json:"warnings"`
}

func scanPhoto(api *laraveltest.Client, content []byte) *webtest.Response {
	return api.Upload("/api/scan", nil, webtest.File{Field: "photo", Name: "struk.jpg", Content: content})
}

// scanOnce posts a photo, expects 200, and checks the body is exactly draft
// and warnings around the photo ID it returns.
func scanOnce(t *testing.T, api *laraveltest.Client, draft, warnings string) string {
	t.Helper()
	res := scanPhoto(api, []byte{1, 2, 3, 4}).AssertOK()
	id := res.JSON[scanned]().PhotoID
	if id == "" {
		t.Fatalf("no photoId in %s", res.Body)
	}
	assertBody(t, res.Body, `{"draft":`+draft+`,"photoId":"`+id+`","warnings":`+warnings+`}`)

	return id
}

func TestScanReturnsDraftAndKeepsTempPhoto(t *testing.T) {
	client, _ := scanClient(t)
	api, user := apiUser(t, client, "admin")

	id := scanOnce(t, api, goodDraft, `[]`)

	photo, err := model.Find[models.Photo](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if photo.UserID != user.ID || !photo.Temp || photo.Filename != id+".jpg" {
		t.Errorf("photo = %+v", photo)
	}
	client.Disk("uploads").AssertContents(id+".jpg", "\x01\x02\x03\x04")
}

func TestScanStoresPNGUnderItsSniffedType(t *testing.T) {
	client, _ := scanClient(t)
	api, _ := apiUser(t, client, "admin")

	// The client's file name says JPEG; the bytes say PNG, and win.
	img := webtest.FakeImage("photo", "struk.png", 4, 4)
	img.Name = "struk.jpg"
	res := api.Upload("/api/scan", nil, img).AssertOK()
	id := res.JSON[scanned]().PhotoID
	client.Disk("uploads").AssertExists(id + ".png")
	api.Get("/photo/"+id).AssertOK().AssertHeader("Content-Type", "image/png")
}

func TestScanAIFailingTwiceFallsBackToEmptyDraft(t *testing.T) {
	cases := map[string]func(int) (map[string]any, error){
		"errors":  func(int) (map[string]any, error) { return nil, errors.New("network") },
		"garbage": func(int) (map[string]any, error) { return nil, nil },
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			client, ai := scanClient(t)
			ai.answer = answer
			api, _ := apiUser(t, client, "admin")

			id := scanOnce(t, api, emptyDraft, `["AI failed to read the receipt"]`)
			if ai.calls != 2 {
				t.Errorf("AI called %d times, want 2", ai.calls)
			}
			// The photo is kept, so the user can still attach it.
			client.Disk("uploads").AssertExists(id + ".jpg")
		})
	}
}

// The scan routes outlive two AI attempts that both run into their deadline
// and answer Bun's fallback, not the framework's 503. Production timeouts
// are checked by value; the request runs with 50 ms attempts to stay fast.
func TestScanOutlivesTwoHangingAIAttempts(t *testing.T) {
	if got, want := scan.RouteTimeout(), 2*scan.AttemptTimeout; got <= want || got <= 30*time.Second {
		t.Fatalf("RouteTimeout = %v, want above 2 attempts (%v) and the 30 s default", got, want)
	}
	shortAttempts(t, 50*time.Millisecond)

	t.Run("api", func(t *testing.T) {
		client, ai := scanClient(t)
		ai.hang = true
		api, _ := apiUser(t, client, "admin")

		id := scanOnce(t, api, emptyDraft, `["AI failed to read the receipt"]`)
		if ai.calls != 2 {
			t.Errorf("AI called %d times, want 2", ai.calls)
		}
		client.Disk("uploads").AssertExists(id + ".jpg")
	})
	t.Run("web", func(t *testing.T) {
		client, _, ai := webScanUser(t)
		ai.hang = true

		webScan(client, []byte{1, 2, 3}).AssertOK().AssertSee("AI failed to read the receipt")
		if ai.calls != 2 {
			t.Errorf("AI called %d times, want 2", ai.calls)
		}
	})
}

func TestScanRetriesOnceThenSucceeds(t *testing.T) {
	client, ai := scanClient(t)
	ai.answer = func(call int) (map[string]any, error) {
		if call == 1 {
			return nil, nil
		}

		return goodReceipt(), nil
	}
	api, _ := apiUser(t, client, "admin")

	scanOnce(t, api, goodDraft, `[]`)
	if ai.calls != 2 {
		t.Errorf("AI called %d times, want 2", ai.calls)
	}
}

func TestScanWithoutAISettingsWarnsAndSkipsAI(t *testing.T) {
	client := tests.New(t)
	ai := &fakeAI{answer: func(int) (map[string]any, error) { return goodReceipt(), nil }}
	services.From(client.Context()).AI = ai
	api, _ := apiUser(t, client, "admin")

	id := scanOnce(t, api, emptyDraft, `["AI is not configured yet"]`)
	if ai.calls != 0 {
		t.Errorf("AI called %d times, want 0", ai.calls)
	}
	client.Disk("uploads").AssertExists(id + ".jpg")
}

func TestScanRateLimit21stWarnsAndRecoversAfterAnHour(t *testing.T) {
	client, ai := scanClient(t)
	api, _ := apiUser(t, client, "admin")
	other, _ := apiUser(t, client, "sari")

	for range 20 {
		scanOnce(t, api, goodDraft, `[]`)
	}
	// Bun answered the 21st scan 200 with a warning, never 429: the photo is
	// still saved, the AI is not called.
	id := scanOnce(t, api, emptyDraft, `["Too many scans, try again later"]`)
	client.Disk("uploads").AssertExists(id + ".jpg")
	if ai.calls != 20 {
		t.Errorf("AI called %d times, want 20", ai.calls)
	}
	// The limit is per user.
	scanOnce(t, other, goodDraft, `[]`)

	client.Travel(time.Hour)
	scanOnce(t, api, goodDraft, `[]`)
}

func TestScanSweepsTempPhotosOlderThanADay(t *testing.T) {
	client, _ := scanClient(t)
	api, user := apiUser(t, client, "admin")
	disk := client.Disk("uploads")

	old := models.Photo{ID: "old-photo", UserID: user.ID, Filename: "old-photo.jpg", Temp: true}
	claimed := models.Photo{ID: "claimed-photo", UserID: user.ID, Filename: "claimed-photo.jpg"}
	gone := models.Photo{ID: "gone-photo", UserID: user.ID, Filename: "gone-photo.jpg", Temp: true}
	for _, p := range []*models.Photo{&old, &claimed, &gone} {
		if err := model.Create(client.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	// Temp's zero value takes the column default (true); claim it explicitly.
	if err := model.Update(client.Context(), &claimed, db.Values{"temp": false}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{old.Filename, claimed.Filename} {
		if err := disk.Put(client.Context(), name, []byte("old")); err != nil {
			t.Fatal(err)
		}
	}

	client.Travel(23 * time.Hour)
	fresh := scanOnce(t, api, goodDraft, `[]`)
	disk.AssertExists(old.Filename)

	client.Travel(2 * time.Hour)
	scanOnce(t, api, goodDraft, `[]`)

	disk.AssertMissing(old.Filename).AssertExists(claimed.Filename).AssertExists(fresh + ".jpg")
	for id, want := range map[string]bool{old.ID: false, gone.ID: false, claimed.ID: true, fresh: true} {
		if ok, err := model.Query[models.Photo]().WhereEq("id", id).Exists(client.Context()); err != nil || ok != want {
			t.Errorf("photo %s exists = %v (%v), want %v", id, ok, err, want)
		}
	}
}

func TestScanRejectsMissingOrOversizedPhoto(t *testing.T) {
	client, ai := scanClient(t)
	api, _ := apiUser(t, client, "admin")

	assertError(t, api.Upload("/api/scan", nil), 400, "photo: photo field is required")
	assertError(t, api.Upload("/api/scan", nil, webtest.File{Field: "other", Name: "x.jpg", Content: []byte{1}}), 400, "photo: photo field is required")
	assertError(t, api.PostJSON("/api/scan", map[string]any{"photo": "x"}), 400, "photo: photo field is required")
	assertError(t, scanPhoto(api, make([]byte, 11<<20)), 400, "photo: max 10MB")

	scanPhoto(api, make([]byte, 10<<20)).AssertOK()
	if ai.calls != 1 {
		t.Errorf("AI called %d times, want 1", ai.calls)
	}
}

func TestScanRequiresBearer(t *testing.T) {
	client, ai := scanClient(t)

	assertError(t, scanPhoto(client, []byte{1}), 401, "unauthorized")
	assertError(t, scanPhoto(client.WithToken("nope"), []byte{1}), 401, "unauthorized")
	if ai.calls != 0 {
		t.Errorf("AI called %d times", ai.calls)
	}
}

func TestScannedPhotoClaimedByTransaction(t *testing.T) {
	client, _ := scanClient(t)
	api, _ := apiUser(t, client, "admin")
	sari, _ := apiUser(t, client, "sari")

	id := scanOnce(t, api, goodDraft, `[]`)

	// Someone else's photo is rejected.
	res := sari.PostJSON("/api/transactions", txBody("tx-sari", set("photo", id)))
	res.AssertStatus(400)
	if !strings.Contains(res.Body, "photo") {
		t.Errorf("body = %s", res.Body)
	}

	api.PostJSON("/api/transactions", txBody("tx-1", set("photo", id), set("source", "scan"))).AssertOK()
	photo, err := model.Find[models.Photo](client.Context(), id)
	if err != nil || photo.Temp {
		t.Errorf("photo = %+v, %v; want claimed", photo, err)
	}
}

func TestUploadsDiskLivesUnderDataDir(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "fresh")
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(tests.Env), laraveltest.RefreshDatabase,
		laraveltest.Env(map[string]string{"DATA_DIR": dataDir}))
	services.From(client.Context()).AI = &fakeAI{answer: func(int) (map[string]any, error) { return nil, nil }}
	api, _ := apiUser(t, client, "admin")

	id := scanOnce(t, api, emptyDraft, `["AI is not configured yet"]`)
	got, err := os.ReadFile(filepath.Join(dataDir, "uploads", id+".jpg"))
	if err != nil || string(got) != "\x01\x02\x03\x04" {
		t.Errorf("uploaded file = %q, %v", got, err)
	}
	api.Get("/photo/" + id).AssertOK()
}

func TestHealthz(t *testing.T) {
	res := tests.New(t).Get("/healthz").AssertStatus(http.StatusOK)
	assertBody(t, res.Body, `{"ok":true}`)
}
