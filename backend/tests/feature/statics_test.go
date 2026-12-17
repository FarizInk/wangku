package feature_test

// Ported from backend/tests/statics.test.ts: static assets are public, never
// redirected to the login page (a guard once ate them in Bun). The admin
// cases of that file belong to the admin port.

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// builtAssets reads the Vite manifest (npm run build must have run) and
// returns the entry's script and first stylesheet.
func builtAssets(t *testing.T) (script, style string) {
	t.Helper()
	raw, err := os.ReadFile("../../public/build/manifest.json")
	if err != nil {
		t.Fatalf("read manifest (run npm run build first): %v", err)
	}
	var manifest map[string]struct {
		File string   `json:"file"`
		CSS  []string `json:"css"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	entry, ok := manifest["resources/js/app.ts"]
	if !ok || entry.File == "" || len(entry.CSS) == 0 {
		t.Fatalf("manifest entry = %+v, want a file and a css", entry)
	}

	return "/build/" + entry.File, "/build/" + entry.CSS[0]
}

func assertStatics(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	script, style := builtAssets(t)
	for path, contentType := range map[string]string{script: "javascript", style: "text/css"} {
		res := client.Get(path).AssertOK()
		if got := res.Header.Get("Content-Type"); !strings.Contains(got, contentType) {
			t.Errorf("%s Content-Type = %q, want %s", path, got, contentType)
		}
	}
	for _, gone := range []string{"/app.css", "/htmx.min.js", "/lucide.min.js"} {
		client.Get(gone).AssertNotFound()
	}
}

func TestStaticAssetsArePublic(t *testing.T) {
	assertStatics(t, tests.New(t))
}

func TestStaticAssetsServeSignedInRegularUsers(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "budi", "pw123456")
	signIn(client, "budi", "pw123456").AssertAuthenticated()

	assertStatics(t, client)
}

// Uptime probes must not create a session (a row per hit with the database
// driver) nor receive cookies.
func TestHealthzStartsNoSession(t *testing.T) {
	res := tests.New(t).Get("/healthz").AssertStatus(http.StatusOK)

	assertBody(t, res.Body, `{"ok":true}`)
	if cookies := res.Header.Values("Set-Cookie"); len(cookies) > 0 {
		t.Errorf("/healthz set cookies %v", cookies)
	}
}
