package feature_test

// Ported from backend/tests/admin.test.ts, plus the admin cases of
// statics.test.ts, the session/token consequences of resetting a password or
// deactivating a user, and the markup of admin.tsx that the Go port checks
// against Bun's.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/transactions"
	"app/uploads"
)

// adminClient seeds the default categories, makes the admin "boss" and signs
// them in through the real login form.
func adminClient(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	tests.QuietSeeders(t)
	client := tests.New(t).Seed("bootstrap")
	admin := makeUser(t, client, "boss", "pw123456")
	if _, err := model.Query[models.User]().WhereEq("id", admin.ID).Update(client.Context(), map[string]any{"role": "admin"}); err != nil {
		t.Fatal(err)
	}
	signIn(client, "boss", "pw123456").AssertAuthenticated()

	return client, admin
}

func userNamed(t *testing.T, client *laraveltest.Client, username string) models.User {
	t.Helper()
	user, err := model.Query[models.User]().WhereEq("username", username).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func setting(t *testing.T, client *laraveltest.Client, key string) string {
	t.Helper()
	row, err := model.Find[models.Setting](client.Context(), key)
	if err != nil {
		t.Fatalf("setting %s: %v", key, err)
	}

	return row.Value
}

func categoryNames(t *testing.T, api *laraveltest.Client, arah string) []string {
	t.Helper()
	list := api.GetJSON("/api/categories?arah=" + arah).AssertOK().JSON[struct {
		Categories []struct {
			Nama string `json:"nama"`
		} `json:"categories"`
	}]()
	var names []string
	for _, c := range list.Categories {
		names = append(names, c.Nama)
	}

	return names
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}

	return false
}

// assertToLogin: auth.Authenticate redirects to the login route's absolute URL.
func assertToLogin(t *testing.T, res *webtest.Response) {
	t.Helper()
	if res.Status != http.StatusFound || !strings.HasSuffix(res.Header.Get("Location"), "/login") {
		t.Errorf("got %d to %q, want a redirect to /login", res.Status, res.Header.Get("Location"))
	}
}

// back is a client that posts the way the Svelte pages do: an Inertia visit
// from the page at path, so a rejection redirects back to it.
func back(client *laraveltest.Client, path string) *laraveltest.Client {
	return client.WithoutRedirects().WithHeader("X-Inertia", "true").WithHeader("Referer", "http://localhost"+path)
}

var adminPages = []string{"/admin", "/admin/users", "/admin/kategori", "/admin/settings", "/admin/apk"}

func TestNonAdminGets403OnAdmin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acting := client.ActingAs(&user)

	for _, path := range adminPages {
		acting.Get(path).AssertForbidden()
	}
	for _, path := range []string{"/admin/users", "/admin/users/x/disable", "/admin/users/x/enable", "/admin/users/x/reset-password", "/admin/kategori", "/admin/kategori/x", "/admin/settings", "/admin/apk"} {
		acting.Post(path, url.Values{}).AssertForbidden()
	}
}

func TestGuestOnAdminGoesToLogin(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	for _, path := range adminPages {
		assertToLogin(t, client.Get(path))
	}
}

// The admin guard is scoped to /admin: statics, the APK and the app's pages
// stay reachable for regular users and guests (statics.test.ts).
func TestAdminGuardStaysInsideAdmin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/unduh/apk").AssertNotFound()
	acting := client.ActingAs(&user)
	acting.Get("/rekap").AssertOK()
	acting.Get("/unduh").AssertOK()
	acting.Get("/unduh/apk").AssertNotFound()
}

func TestAdminCreatesDisablesResetsUsers(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/users", url.Values{"username": {"sari"}, "password": {"pw123456"}}).
		AssertFound().AssertHeader("Location", "/admin/users")
	sari := userNamed(t, client, "sari")
	if sari.Role != "user" || !sari.IsActive() || sari.Password == "pw123456" || !strings.HasPrefix(sari.Password, "$2") {
		t.Errorf("created user = %+v, want an active bcrypt-hashed member", sari)
	}
	signIn(client.NewBrowser().WithoutRedirects(), "sari", "pw123456").AssertFound()

	client.WithoutRedirects().Post("/admin/users/"+sari.ID+"/disable", nil).
		AssertFound().AssertHeader("Location", "/admin/users")
	attempt(client.NewBrowser(), "sari", "pw123456").AssertInvalidMessage("username", "Incorrect username or password")

	client.WithoutRedirects().Post("/admin/users/"+sari.ID+"/enable", nil).
		AssertFound().AssertHeader("Location", "/admin/users")
	client.WithoutRedirects().Post("/admin/users/"+sari.ID+"/reset-password", url.Values{"password": {"passwordbaru9"}}).
		AssertFound().AssertHeader("Location", "/admin/users")
	attempt(client.NewBrowser().WithoutRedirects(), "sari", "pw123456").AssertInvalidMessage("username", "Incorrect username or password")
	signIn(client.NewBrowser().WithoutRedirects(), "sari", "passwordbaru9").AssertFound()

}

// Every success flashes today's copy as a toast on the page it lands on.
func TestAdminActionsToastTheirSuccess(t *testing.T) {
	client, _ := adminClient(t)

	client.Post("/admin/users", url.Values{"username": {"sari"}, "password": {"pw123456"}}).
		AssertOK().AssertInertia("Admin/Users").AssertFlash("toast", "User created.")
	sari := userNamed(t, client, "sari")
	client.Post("/admin/users/"+sari.ID+"/reset-password", url.Values{"password": {"passwordbaru9"}}).
		AssertOK().AssertInertia("Admin/Users").AssertFlash("toast", "Password reset.")
	client.Post("/admin/users/"+sari.ID+"/disable", nil).
		AssertOK().AssertInertia("Admin/Users").AssertFlash("toast", "User deactivated.")
	client.Post("/admin/users/"+sari.ID+"/enable", nil).
		AssertOK().AssertInertia("Admin/Users").AssertFlash("toast", "User activated.")

	food := categoryID(t, client, "out", "Food")
	client.Post("/admin/kategori", url.Values{"arah": {"out"}, "nama": {"Pets"}}).
		AssertOK().AssertInertia("Admin/Categories").AssertFlash("toast", "Category added.")
	client.Post("/admin/kategori/"+food, url.Values{"nama": {"Kuliner"}}).
		AssertOK().AssertInertia("Admin/Categories").AssertFlash("toast", "Category renamed.")
	client.Post("/admin/settings", url.Values{"base_url": {"https://r.example/v1"}, "model": {"m"}}).
		AssertOK().AssertInertia("Admin/Settings").AssertFlash("toast", "AI settings saved.")
	uploadAPK(client, []byte{1}).AssertOK().AssertInertia("Admin/Apk").AssertFlash("toast", "APK ready to download.")
}

func TestCreateUserTakenUsernameIs400(t *testing.T) {
	client, _ := adminClient(t)

	back(client, "/admin/users").Post("/admin/users", url.Values{"username": {"boss"}, "password": {"pw123456"}}).
		AssertRedirect("/admin/users").
		AssertInvalidMessage("username", `username "boss" is already taken`)
	if n, err := model.Query[models.User]().WhereEq("username", "boss").Count(client.Context()); err != nil || n != 1 {
		t.Errorf("%d users named boss (err %v), want 1", n, err)
	}
}

func TestResetPasswordLogsUserOutEverywhere(t *testing.T) {
	client, _ := adminClient(t)
	sari := makeUser(t, client, "sari", "pw123456")
	browser := client.NewBrowser()
	signIn(browser, "sari", "pw123456").AssertAuthenticatedAs(&sari)
	api := client.NewBrowser().WithToken(login(t, client.NewBrowser(), "sari", "pw123456"))
	api.GetJSON("/api/categories?arah=out").AssertOK()

	client.Post("/admin/users/"+sari.ID+"/reset-password", url.Values{"password": {"passwordbaru9"}}).AssertOK()

	browser.Get("/").AssertOK().AssertGuest().AssertInertia("Landing")
	assertError(t, api.GetJSON("/api/categories?arah=out"), http.StatusUnauthorized, "unauthorized")
	if n, err := model.Query[models.APIToken]().WhereEq("user_id", sari.ID).Count(client.Context()); err != nil || n != 0 {
		t.Errorf("sari has %d tokens (err %v), want 0", n, err)
	}
	// The admin who reset it stays signed in.
	client.WithoutRedirects().Get("/admin/users").AssertOK()
}

// Resetting their own password keeps the admin signed in on this device and
// logs every other device out.
func TestAdminResettingOwnPasswordStaysSignedIn(t *testing.T) {
	client, admin := adminClient(t)
	other := client.NewBrowser()
	signIn(other, "boss", "pw123456").AssertAuthenticatedAs(&admin)
	api := client.NewBrowser().WithToken(login(t, client.NewBrowser(), "boss", "pw123456"))

	client.WithoutRedirects().Post("/admin/users/"+admin.ID+"/reset-password", url.Values{"password": {"passwordbaru9"}}).
		AssertFound().AssertHeader("Location", "/admin/users")

	client.WithoutRedirects().Get("/admin/users").AssertOK().AssertAuthenticatedAs(&admin)
	other.Get("/").AssertOK().AssertGuest()
	assertError(t, api.GetJSON("/api/categories?arah=out"), http.StatusUnauthorized, "unauthorized")
	signIn(client.NewBrowser().WithoutRedirects(), "boss", "passwordbaru9").AssertFound()
}

func TestDeactivateRevokesTokens(t *testing.T) {
	client, _ := adminClient(t)
	sari := makeUser(t, client, "sari", "pw123456")
	browser := client.NewBrowser()
	signIn(browser, "sari", "pw123456").AssertAuthenticatedAs(&sari)
	api := client.NewBrowser().WithToken(login(t, client.NewBrowser(), "sari", "pw123456"))

	client.Post("/admin/users/"+sari.ID+"/disable", nil).AssertOK().AssertInertia("Admin/Users").
		AssertProp("users.2.active", false)

	if n, err := model.Query[models.APIToken]().WhereEq("user_id", sari.ID).Count(client.Context()); err != nil || n != 0 {
		t.Errorf("sari has %d tokens (err %v), want 0", n, err)
	}
	browser.Get("/").AssertOK().AssertGuest()
	// Activating again does not bring the token back.
	client.Post("/admin/users/"+sari.ID+"/enable", nil).AssertOK()
	assertError(t, api.GetJSON("/api/categories?arah=out"), http.StatusUnauthorized, "unauthorized")
}

func TestAdminRenamesGlobalCategory(t *testing.T) {
	client, _ := adminClient(t)
	food := categoryID(t, client, "out", "Food")

	client.WithoutRedirects().Post("/admin/kategori/"+food, url.Values{"nama": {"Kuliner"}}).
		AssertFound().AssertHeader("Location", "/admin/kategori")

	api := client.NewBrowser().WithToken(login(t, client.NewBrowser(), "boss", "pw123456"))
	if names := categoryNames(t, api, "out"); !contains(names, "Kuliner") || contains(names, "Food") {
		t.Errorf("categories = %v, want Kuliner instead of Food", names)
	}
}

func TestAdminRenameToATakenNameSaysItExists(t *testing.T) {
	client, _ := adminClient(t)
	food := categoryID(t, client, "out", "Food")

	back(client, "/admin/kategori").Post("/admin/kategori/"+food, url.Values{"nama": {"Transport"}}).
		AssertRedirect("/admin/kategori").
		AssertInvalidMessage("nama", "Category already exists.")
}

func TestAdminCannotRenameAUsersOwnCategory(t *testing.T) {
	client, admin := adminClient(t)
	own := models.Category{UserID: &admin.ID, Arah: "out", Nama: "Mine"}
	if err := model.Create(client.Context(), &own); err != nil {
		t.Fatal(err)
	}

	back(client, "/admin/kategori").Post("/admin/kategori/"+own.ID, url.Values{"nama": {"Renamed"}}).
		AssertRedirect("/admin/kategori").
		AssertInvalidMessage("nama", "Only global categories can be renamed.")
}

func TestAdminAddsGlobalCategory(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/kategori", url.Values{"arah": {"out"}, "nama": {"Peliharaan"}}).
		AssertFound().AssertHeader("Location", "/admin/kategori")

	// Global: another user sees it too, not as their own.
	other, _ := apiUser(t, client, "budi")
	if names := categoryNames(t, other, "out"); !contains(names, "Peliharaan") {
		t.Errorf("budi's categories = %v, want Peliharaan", names)
	}
	cat, err := model.Query[models.Category]().WhereEq("nama", "Peliharaan").First(client.Context())
	if err != nil || cat.UserID != nil || cat.Arah != "out" {
		t.Errorf("category = %+v (err %v), want a global expense category", cat, err)
	}

	back(client, "/admin/kategori").Post("/admin/kategori", url.Values{"arah": {"out"}, "nama": {"Peliharaan"}}).
		AssertRedirect("/admin/kategori").
		AssertInvalidMessage("nama", "Category already exists.")
	// Anything but "in" is an expense category.
	client.Post("/admin/kategori", url.Values{"arah": {"sideways"}, "nama": {"Odd"}}).AssertOK()
	if cat, err := model.Query[models.Category]().WhereEq("nama", "Odd").First(client.Context()); err != nil || cat.Arah != "out" {
		t.Errorf("Odd = %+v (err %v), want arah out", cat, err)
	}
}

func TestAdminSettingsStoresKeysAndKeepsTheSavedOne(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/settings", url.Values{
		"base_url": {"https://9router.example/v1"},
		"model":    {"gpt-4o-mini"},
		"api_key":  {"sk-RAHASIA-123"},
	}).AssertFound().AssertHeader("Location", "/admin/settings")
	for key, want := range map[string]string{"ai_base_url": "https://9router.example/v1", "ai_model": "gpt-4o-mini", "ai_api_key": "sk-RAHASIA-123"} {
		if got := setting(t, client, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	// An empty API key keeps the saved one.
	client.Post("/admin/settings", url.Values{"base_url": {"https://9router.example/v1"}, "model": {"gpt-4o-mini"}, "api_key": {""}}).
		AssertOK().AssertInertia("Admin/Settings").AssertFlash("toast", "AI settings saved.").
		AssertDontSee("sk-RAHASIA-123")
	if got := setting(t, client, "ai_api_key"); got != "sk-RAHASIA-123" {
		t.Errorf("ai_api_key = %q, want it kept", got)
	}
}

// The stored key never reaches the browser: not as a prop, not in the page
// markup, only as the fact that one is saved.
func TestSettingsNeverSendsTheAPIKey(t *testing.T) {
	client, _ := adminClient(t)
	client.Get("/admin/settings").AssertOK().AssertInertia("Admin/Settings").
		AssertProp("hasKey", false).
		AssertProp("baseUrl", "").
		AssertProp("model", "")

	client.Post("/admin/settings", url.Values{
		"base_url": {"https://9router.example/v1"},
		"model":    {"gpt-4o-mini"},
		"api_key":  {"sk-RAHASIA-123"},
	}).AssertOK().AssertDontSee("sk-RAHASIA-123")

	client.Get("/admin/settings").AssertOK().AssertInertia("Admin/Settings").
		AssertProp("hasKey", true).
		AssertProp("baseUrl", "https://9router.example/v1").
		AssertProp("model", "gpt-4o-mini").
		AssertPropMissing("apiKey").
		AssertPropMissing("api_key").
		AssertPropMissing("settings.apiKey").
		AssertDontSee("sk-RAHASIA-123")
}

func uploadAPK(client *laraveltest.Client, content []byte) *webtest.Response {
	return client.Upload("/admin/apk", nil, webtest.File{Field: "apk", Name: "whatever.apk", Content: content})
}

func TestUploadedAPKIsPublicDownload(t *testing.T) {
	client, _ := adminClient(t)
	client.Get("/admin/apk").AssertOK().AssertInertia("Admin/Apk").AssertProp("installed", false)

	uploadAPK(client.WithoutRedirects(), []byte{1, 2, 3}).
		AssertFound().AssertHeader("Location", "/admin/apk")
	client.Disk("uploads").AssertContents("apk/wangku.apk", "\x01\x02\x03")
	if got := setting(t, client, "apk_filename"); got != "wangku.apk" {
		t.Errorf("apk_filename = %q", got)
	}
	client.Get("/admin/apk").AssertOK().AssertInertia("Admin/Apk").AssertProp("installed", true)

	for name, dl := range map[string]*laraveltest.Client{"admin": client, "guest": client.NewBrowser()} {
		res := dl.Get("/unduh/apk").AssertOK()
		if got := res.Header.Get("Content-Type"); got != "application/vnd.android.package-archive" {
			t.Errorf("%s: Content-Type = %q", name, got)
		}
		if got := res.Header.Get("Content-Disposition"); got != `attachment; filename="wangku.apk"` {
			t.Errorf("%s: Content-Disposition = %q", name, got)
		}
		if res.Body != "\x01\x02\x03" {
			t.Errorf("%s: body = %q", name, res.Body)
		}
	}

	// A new upload replaces the file.
	uploadAPK(client, []byte{9, 9}).AssertOK()
	client.Disk("uploads").AssertContents("apk/wangku.apk", "\x09\x09")
}

func TestAPKUploadWithoutFileGoesBack(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/apk", url.Values{}).AssertFound().AssertHeader("Location", "/admin/apk")
	if exists, _ := model.Query[models.Setting]().WhereEq("key", "apk_filename").Exists(client.Context()); exists {
		t.Error("apk_filename set without an upload")
	}
}

func TestAPKDownloadBeforeUploadIs404(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/unduh/apk").AssertNotFound()
	if !strings.Contains(res.Body, "APK not uploaded yet") {
		t.Errorf("body = %q", res.Body)
	}
	if err := model.Create(client.Context(), &models.Setting{ID: "apk_filename", Value: "wangku.apk"}); err != nil {
		t.Fatal(err)
	}
	res = client.Get("/unduh/apk").AssertNotFound()
	if !strings.Contains(res.Body, "APK not found") {
		t.Errorf("body = %q", res.Body)
	}
}

func TestUnduhPageNeedsLogin(t *testing.T) {
	client := tests.New(t)
	assertToLogin(t, client.WithoutRedirects().Get("/unduh"))

	user := client.Create(factories.User)
	acting := client.ActingAs(&user)
	acting.Get("/unduh").AssertOK().
		AssertInertia("Download").
		AssertProp("apkAvailable", false).
		AssertProp("url", "/unduh/apk").
		AssertSee("Download · Wangku")

	// Once an APK is uploaded the page says how big it is.
	if err := uploads.Disk().Put(client.Context(), "apk/wangku.apk", make([]byte, 5*1024*1024+512*1024)); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Setting{ID: "apk_filename", Value: "wangku.apk"}); err != nil {
		t.Fatal(err)
	}
	acting.Get("/unduh").AssertOK().
		AssertProp("apkAvailable", true).
		AssertProp("sizeLabel", "5.5 MB")
}

func TestAdminOverviewCountsThirtyDays(t *testing.T) {
	client, admin := adminClient(t)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	upsert(t, client, admin, webTx(func(in *transactions.Input) { in.UpdatedAt = "2026-12-10T10:00:00.000Z" }))
	upsert(t, client, admin, webTx(func(in *transactions.Input) { in.UpdatedAt = "2026-11-01T10:00:00.000Z" }))
	deleted := webTx(func(in *transactions.Input) { in.UpdatedAt = "2026-12-11T10:00:00.000Z" })
	upsert(t, client, admin, deleted)
	if _, err := model.Query[models.Transaction]().WhereEq("id", deleted.ID).Update(client.Context(), map[string]any{"deleted": true}); err != nil {
		t.Fatal(err)
	}

	// bootstrap admin + boss = 2 users; one live transaction in 30 days; no scans.
	client.Get("/admin").AssertOK().
		AssertInertia("Admin/Dashboard").
		AssertTitle("Admin · Wangku").
		AssertProp("users", 2).
		AssertProp("transactions", 1).
		AssertProp("scans", 0)
}

// A regular user's Inertia visit to /admin gets today's 403, as the Error page.
func TestAdminAsRegularUserByInertiaVisit(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	version := client.WithoutRedirects().WithHeader("X-Inertia", "true").Get("/rekap").Header.Get("X-Inertia-Version")
	client.ActingAs(&user).WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).Get("/admin").
		AssertStatus(http.StatusForbidden).
		AssertInertia("Error").
		AssertProp("error.status", 403)
}

func TestAdminPagesRenderTheirProps(t *testing.T) {
	client, admin := adminClient(t)
	makeUser(t, client, "sari", "pw123456")
	off := makeUser(t, client, "zed", "pw123456")
	deactivate(t, client, &off)

	for path, title := range map[string]string{
		"/admin": "Admin", "/admin/users": "Users", "/admin/kategori": "Categories", "/admin/settings": "Settings", "/admin/apk": "APK",
	} {
		client.Get(path).AssertOK().AssertTitle(title + " · Wangku")
	}

	// Active users first, then by name: the bootstrap admin, boss, sari, and
	// zed (inactive) last.
	client.Get("/admin/users").AssertOK().AssertInertia("Admin/Users").
		AssertProp("users.0.username", "admin").
		AssertProp("users.0.self", false).
		AssertProp("users.1.username", "boss").
		AssertProp("users.1.id", admin.ID).
		AssertProp("users.1.admin", true).
		AssertProp("users.1.self", true).
		AssertProp("users.1.initial", "B").
		AssertProp("users.2.username", "sari").
		AssertProp("users.2.admin", false).
		AssertProp("users.3.username", "zed").
		AssertProp("users.3.active", false)

	hues := categoryHues(t, client, admin)
	client.Get("/admin/kategori").AssertOK().AssertInertia("Admin/Categories").
		AssertProp("out.0.name", "Bills").
		AssertProp("out.0.id", categoryID(t, client, "out", "Bills")).
		AssertProp("out.0.hue", hues["out/Bills"])
	client.Get("/admin/kategori").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("out", 7).Count("in", 4).Etc()
	})
}
