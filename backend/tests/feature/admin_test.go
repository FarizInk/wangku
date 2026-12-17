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

	client.Get("/app.css").AssertOK()
	client.Get("/unduh/apk").AssertNotFound()
	acting := client.ActingAs(&user)
	acting.Get("/app.css").AssertOK()
	acting.Get("/rekap").AssertOK()
	acting.Get("/unduh").AssertOK()
	acting.Get("/unduh/apk").AssertNotFound()
}

func TestAdminCreatesDisablesResetsUsers(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/users", url.Values{"username": {"sari"}, "password": {"pw123456"}}).
		AssertFound().AssertHeader("Location", "/admin/users?ok=user-dibuat")
	sari := userNamed(t, client, "sari")
	if sari.Role != "user" || !sari.IsActive() || sari.Password == "pw123456" || !strings.HasPrefix(sari.Password, "$2") {
		t.Errorf("created user = %+v, want an active bcrypt-hashed member", sari)
	}
	signIn(client.NewBrowser().WithoutRedirects(), "sari", "pw123456").AssertFound()

	client.WithoutRedirects().Post("/admin/users/"+sari.ID+"/disable", nil).
		AssertFound().AssertHeader("Location", "/admin/users?ok=pengguna-nonaktif")
	attempt(client.NewBrowser(), "sari", "pw123456").AssertInvalidMessage("username", "Incorrect username or password")

	client.WithoutRedirects().Post("/admin/users/"+sari.ID+"/enable", nil).
		AssertFound().AssertHeader("Location", "/admin/users?ok=pengguna-aktif")
	client.WithoutRedirects().Post("/admin/users/"+sari.ID+"/reset-password", url.Values{"password": {"passwordbaru9"}}).
		AssertFound().AssertHeader("Location", "/admin/users?ok=password-direset")
	attempt(client.NewBrowser().WithoutRedirects(), "sari", "pw123456").AssertInvalidMessage("username", "Incorrect username or password")
	signIn(client.NewBrowser().WithoutRedirects(), "sari", "passwordbaru9").AssertFound()

	client.Get("/admin/users?ok=password-direset").AssertOK().AssertSee("Password reset.")
}

func TestCreateUserTakenUsernameIs400(t *testing.T) {
	client, _ := adminClient(t)

	client.Post("/admin/users", url.Values{"username": {"boss"}, "password": {"pw123456"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee(`<p class="text-w-expense">username &#34;boss&#34; is already taken</p>`).
		AssertSee("<title>Error · Wangku</title>")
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
		AssertFound().AssertHeader("Location", "/admin/users?ok=password-direset")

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

	client.Post("/admin/users/"+sari.ID+"/disable", nil).AssertOK().AssertSee("User deactivated.").AssertSee("inactive")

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
		AssertFound().AssertHeader("Location", "/admin/kategori?ok=kategori-dinama")

	api := client.NewBrowser().WithToken(login(t, client.NewBrowser(), "boss", "pw123456"))
	if names := categoryNames(t, api, "out"); !contains(names, "Kuliner") || contains(names, "Food") {
		t.Errorf("categories = %v, want Kuliner instead of Food", names)
	}
}

func TestAdminRenameToATakenNameSaysItExists(t *testing.T) {
	client, _ := adminClient(t)
	food := categoryID(t, client, "out", "Food")

	client.Post("/admin/kategori/"+food, url.Values{"nama": {"Transport"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee(`<p class="text-w-expense">Category already exists.</p>`)
}

func TestAdminCannotRenameAUsersOwnCategory(t *testing.T) {
	client, admin := adminClient(t)
	own := models.Category{UserID: &admin.ID, Arah: "out", Nama: "Mine"}
	if err := model.Create(client.Context(), &own); err != nil {
		t.Fatal(err)
	}

	client.Post("/admin/kategori/"+own.ID, url.Values{"nama": {"Renamed"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee(`<p class="text-w-expense">Only global categories can be renamed.</p>`)
}

func TestAdminAddsGlobalCategory(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/kategori", url.Values{"arah": {"out"}, "nama": {"Peliharaan"}}).
		AssertFound().AssertHeader("Location", "/admin/kategori?ok=kategori-ditambah")

	// Global: another user sees it too, not as their own.
	other, _ := apiUser(t, client, "budi")
	if names := categoryNames(t, other, "out"); !contains(names, "Peliharaan") {
		t.Errorf("budi's categories = %v, want Peliharaan", names)
	}
	cat, err := model.Query[models.Category]().WhereEq("nama", "Peliharaan").First(client.Context())
	if err != nil || cat.UserID != nil || cat.Arah != "out" {
		t.Errorf("category = %+v (err %v), want a global expense category", cat, err)
	}

	client.Post("/admin/kategori", url.Values{"arah": {"out"}, "nama": {"Peliharaan"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee(`<p class="text-w-expense">Category already exists.</p>`)
	// Anything but "in" is an expense category.
	client.Post("/admin/kategori", url.Values{"arah": {"sideways"}, "nama": {"Odd"}}).AssertOK()
	if cat, err := model.Query[models.Category]().WhereEq("nama", "Odd").First(client.Context()); err != nil || cat.Arah != "out" {
		t.Errorf("Odd = %+v (err %v), want arah out", cat, err)
	}
}

func TestAdminSettingsStoresKeysAndNeverShowsTheAPIKey(t *testing.T) {
	client, _ := adminClient(t)

	client.WithoutRedirects().Post("/admin/settings", url.Values{
		"base_url": {"https://9router.example/v1"},
		"model":    {"gpt-4o-mini"},
		"api_key":  {"sk-RAHASIA-123"},
	}).AssertFound().AssertHeader("Location", "/admin/settings?ok=ai-tersimpan")
	for key, want := range map[string]string{"ai_base_url": "https://9router.example/v1", "ai_model": "gpt-4o-mini", "ai_api_key": "sk-RAHASIA-123"} {
		if got := setting(t, client, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	client.Get("/admin/settings").AssertOK().
		AssertDontSee("sk-RAHASIA-123").
		AssertSee("https://9router.example/v1").
		AssertSee("gpt-4o-mini").
		AssertSee(`placeholder="••••••••"`).
		AssertSee(">saved</span>")

	// An empty API key keeps the saved one.
	client.Post("/admin/settings", url.Values{"base_url": {"https://9router.example/v1"}, "model": {"gpt-4o-mini"}, "api_key": {""}}).
		AssertOK().AssertSee("AI settings saved.")
	if got := setting(t, client, "ai_api_key"); got != "sk-RAHASIA-123" {
		t.Errorf("ai_api_key = %q, want it kept", got)
	}
}

func TestSettingsPageWithoutKeyAsksForOne(t *testing.T) {
	client, _ := adminClient(t)

	client.Get("/admin/settings").AssertOK().
		AssertSee(`placeholder="paste API key here"`).
		AssertDontSee(">saved</span>")
}

func uploadAPK(client *laraveltest.Client, content []byte) *webtest.Response {
	return client.Upload("/admin/apk", nil, webtest.File{Field: "apk", Name: "whatever.apk", Content: content})
}

func TestUploadedAPKIsPublicDownload(t *testing.T) {
	client, _ := adminClient(t)
	client.Get("/admin/apk").AssertOK().AssertSee("No APK installed yet.")

	uploadAPK(client.WithoutRedirects(), []byte{1, 2, 3}).
		AssertFound().AssertHeader("Location", "/admin/apk?ok=apk-terpasang")
	client.Disk("uploads").AssertContents("apk/wangku.apk", "\x01\x02\x03")
	if got := setting(t, client, "apk_filename"); got != "wangku.apk" {
		t.Errorf("apk_filename = %q", got)
	}
	client.Get("/admin/apk?ok=apk-terpasang").AssertOK().
		AssertSee("APK ready to download.").
		AssertSee("APK installed — users download it at")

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

	res := client.Get("/admin").AssertOK().
		AssertSee("<title>Admin · Wangku</title>").
		AssertSee("Users").
		AssertSee("30-day activity")
	// bootstrap admin + boss = 2 users; one live transaction in 30 days; no scans.
	assertFragments(t, "overview", res.Body,
		`<div class="text-3xl font-bold tabular-nums">2</div>`,
		`<div class="text-3xl font-bold tabular-nums">1</div>`,
		`<div class="text-3xl font-bold tabular-nums">0</div>`,
	)
}

func TestAdminPagesMatchBunMarkup(t *testing.T) {
	client, admin := adminClient(t)
	makeUser(t, client, "sari", "pw123456")
	off := makeUser(t, client, "zed", "pw123456")
	deactivate(t, client, &off)

	for path, title := range map[string]string{
		"/admin": "Admin", "/admin/users": "Users", "/admin/kategori": "Categories", "/admin/settings": "Settings", "/admin/apk": "APK",
	} {
		res := client.Get(path).AssertOK().AssertSee("<title>" + title + " · Wangku</title>")
		assertCSRFWired(t, res.Body)
		assertFragments(t, path, res.Body,
			`<nav class="flex flex-wrap gap-1 bg-w-surface rounded-2xl border border-w-halo p-1.5 mb-5">`,
			`<a href="/" class="shrink-0 text-sm text-w-soft hover:text-w-brand w-motion-sm flex items-center gap-1">`,
		)
		if !strings.Contains(res.Body, `href="`+path+`"
               class="w-motion-sm flex items-center gap-1.5 rounded-xl px-3 py-2 text-sm font-medium bg-w-brand text-white shadow-sm"
               aria-current="page">`) {
			t.Errorf("%s: its nav pill is not active", path)
		}
	}

	users := client.Get("/admin/users").AssertOK().Body
	assertFragments(t, "users", users,
		`<form method="post" action="/admin/users" class="bg-w-surface rounded-2xl border border-w-halo shadow-sm w-fade p-4 mb-4 flex flex-wrap gap-3 items-end">`,
		`<input name="password" type="text" required autocomplete="off" placeholder="user changes it later" class="bg-w-sunken border border-w-halo rounded-xl px-4 py-3 text-body text-w-ink placeholder:text-w-faint focus:border-w-brand focus:ring-2 focus:ring-w-brand/20 outline-none w-full mt-1.5">`,
		`<form method="post" action="/admin/users/`+off.ID+`/enable" class="contents">`,
		`<span class="text-[10px] font-semibold px-1.5 py-0.5 rounded-md bg-w-expense-bg text-w-expense">inactive</span>`,
		`<span class="text-[10px] font-semibold px-1.5 py-0.5 rounded-md bg-w-brand/10 text-w-brand">admin</span>`,
		`onsubmit="return confirm('Deactivate this user?')"`,
		`<form method="post" action="/admin/users/`+admin.ID+`/disable"
              class="hidden">`,
		`<p class="text-xs text-w-faint mt-3">Deactivated users can't log in; their data stays safe on the server.</p>`,
	)
	// Active users first, then by name: boss before sari, zed (inactive) last.
	if b, s, z := strings.Index(users, ">B<"), strings.Index(users, ">S<"), strings.Index(users, ">Z<"); !(b < s && s < z) {
		t.Errorf("user order boss=%d sari=%d zed=%d", b, s, z)
	}

	kategori := client.Get("/admin/kategori").AssertOK().Body
	assertFragments(t, "kategori", kategori,
		`<div class="bg-w-surface rounded-2xl border border-w-halo shadow-sm w-stagger divide-y divide-w-halo overflow-hidden" data-arah="out">`,
		`<h2 class="text-sm font-semibold mb-2 px-1">Expense <span class="text-w-faint font-normal">· 7</span></h2>`,
		`<h2 class="text-sm font-semibold mb-2 px-1">Income <span class="text-w-faint font-normal">· 4</span></h2>`,
		`<input name="nama" value="Food" required class="bg-w-sunken border border-w-halo rounded-lg px-3 py-2.5 text-sm text-w-ink placeholder:text-w-faint focus:border-w-brand focus:ring-2 focus:ring-w-brand/20 outline-none w-36 md:w-44">`,
	)

	apk := client.Get("/admin/apk").AssertOK().Body
	assertFragments(t, "apk", apk,
		`<form method="post" action="/admin/apk" enctype="multipart/form-data" class="space-y-3">`,
		`<input type="file" name="apk" accept=".apk" required`,
	)
}
