package feature_test

// The Inertia client posts useForm and router.post data as JSON, not as
// urlencoded fields. These tests post the way the pages do.

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func inertiaJSON(client *laraveltest.Client, referer string) *laraveltest.Client {
	return back(client, referer)
}

func TestWebLoginTakesAnInertiaJSONVisit(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	inertiaJSON(client, "/login").PostJSON("/login", map[string]any{"username": " admin ", "password": "pw123456"}).
		AssertRedirect("/").
		AssertAuthenticated()
}

// PostJSON asks for JSON, so the rejection is the 422 body, not a redirect.
func TestWebLoginJSONRejectionGoesBackWithTheMessage(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	inertiaJSON(client, "/login").PostJSON("/login", map[string]any{"username": "admin", "password": "salah"}).
		AssertStatus(422).
		AssertInvalidMessage("username", "Incorrect username or password").
		AssertGuest()
}

func TestAdminSettingsTakeAnInertiaJSONVisit(t *testing.T) {
	client, _ := adminClient(t)
	save := func(body map[string]any) {
		inertiaJSON(client, "/admin/settings").PostJSON("/admin/settings", body).AssertRedirect("/admin/settings")
	}

	save(map[string]any{"base_url": "https://a.example/v1", "model": "m1", "api_key": "sk-ONE"})
	save(map[string]any{"base_url": "https://b.example/v1", "model": "m2", "api_key": ""})

	for key, want := range map[string]string{"ai_base_url": "https://b.example/v1", "ai_model": "m2", "ai_api_key": "sk-ONE"} {
		if got := setting(t, client, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestAdminPasswordResetTakesAnInertiaJSONVisit(t *testing.T) {
	client, _ := adminClient(t)
	sari := makeUser(t, client, "sari", "pw123456")

	inertiaJSON(client, "/admin/users").PostJSON("/admin/users/"+sari.ID+"/reset-password", map[string]any{"password": "passwordbaru9"}).
		AssertRedirect("/admin/users")

	signIn(client.NewBrowser().WithoutRedirects(), "sari", "passwordbaru9").AssertFound().AssertAuthenticated()
	signIn(client.NewBrowser().WithoutRedirects(), "sari", "pw123456").AssertFound().AssertGuest()
}

func TestAdminCategoriesTakeAnInertiaJSONVisit(t *testing.T) {
	client, _ := adminClient(t)

	inertiaJSON(client, "/admin/kategori").PostJSON("/admin/kategori", map[string]any{"arah": "in", "nama": "Gaji Review"}).
		AssertRedirect("/admin/kategori")
	cat, err := model.Query[models.Category]().WhereEq("nama", "Gaji Review").First(client.Context())
	if err != nil || cat.UserID != nil || cat.Arah != "in" {
		t.Fatalf("category = %+v (err %v), want a global income category", cat, err)
	}

	inertiaJSON(client, "/admin/kategori").PostJSON("/admin/kategori/"+cat.ID, map[string]any{"nama": "Bonus Review"}).
		AssertRedirect("/admin/kategori")
	got, err := model.Find[models.Category](client.Context(), cat.ID)
	if err != nil || got.Nama != "Bonus Review" {
		t.Errorf("category = %+v (err %v), want it renamed", got, err)
	}
}

// An empty name or password, as an unfilled JSON form would post, is refused
// instead of stored.
func TestAdminRefusesEmptyCategoryNameAndPassword(t *testing.T) {
	client, _ := adminClient(t)
	sari := makeUser(t, client, "sari", "pw123456")

	inertiaJSON(client, "/admin/kategori").PostJSON("/admin/kategori", map[string]any{"arah": "out", "nama": "  "}).
		AssertStatus(422).AssertInvalidMessage("nama", "Enter a category name.")
	inertiaJSON(client, "/admin/users").PostJSON("/admin/users/"+sari.ID+"/reset-password", map[string]any{"password": ""}).
		AssertStatus(422).AssertInvalidMessage("password", "Use at least 8 characters.")
	// The old password still works.
	signIn(client.NewBrowser().WithoutRedirects(), "sari", "pw123456").AssertFound().AssertHeader("Location", "/")
}
