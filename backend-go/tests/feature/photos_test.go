package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
)

// GET /photo/{id} serves the Android client (bearer) and the web app (session
// cookie); another user's photo is 404 and a guest is 401, as in Bun's
// photos.ts.

func TestPhotoViaBearerOwnerOnly(t *testing.T) {
	client, _ := scanClient(t, authOption())
	api, _ := apiUser(t, client, "admin")
	sari, _ := apiUser(t, client, "sari")
	id := scanOnce(t, api, goodDraft, `[]`)

	res := api.Get("/photo/"+id).AssertOK().AssertHeader("Content-Type", "image/jpeg").AssertHeader("Content-Disposition", "inline")
	if res.Body != "\x01\x02\x03\x04" {
		t.Errorf("body = %q", res.Body)
	}
	assertError(t, sari.Get("/photo/"+id), 404, "not found")
	assertError(t, api.Get("/photo/no-such-photo"), 404, "not found")
}

func TestPhotoViaWebSession(t *testing.T) {
	client, _ := scanClient(t, authOption())
	api, user := apiUser(t, client, "admin")
	id := scanOnce(t, api, goodDraft, `[]`)

	browser := client.NewBrowser()
	webLogin(browser, user.Username, "pw123456").AssertAuthenticatedAs(&user)
	browser.Get("/photo/"+id).AssertOK().AssertHeader("Content-Type", "image/jpeg")

	// A bad bearer falls back to the session, as Bun's photoAuth did.
	browser.WithToken("nope").Get("/photo/" + id).AssertOK()

	// The session of another user sees 404.
	sari := client.NewBrowser()
	makeUser(t, client, "sari", "pw123456")
	webLogin(sari, "sari", "pw123456")
	assertError(t, sari.Get("/photo/"+id), 404, "not found")
}

func TestPhotoGuestIs401JSON(t *testing.T) {
	client, _ := scanClient(t, authOption())
	api, _ := apiUser(t, client, "admin")
	id := scanOnce(t, api, goodDraft, `[]`)

	guest := client.NewBrowser()
	// Bun answered every guest 401 {"error":"unauthorized"}, browser or not.
	assertError(t, guest.Get("/photo/"+id), 401, "unauthorized")
	assertError(t, guest.GetJSON("/photo/"+id), 401, "unauthorized")
	assertError(t, guest.WithToken("nope").Get("/photo/"+id), 401, "unauthorized")
}

func TestPhotoRowWithoutFileIs404(t *testing.T) {
	client, _ := scanClient(t)
	api, user := apiUser(t, client, "admin")
	photo := models.Photo{ID: "lost", UserID: user.ID, Filename: "lost.jpg", Temp: true}
	if err := model.Create(client.Context(), &photo); err != nil {
		t.Fatal(err)
	}

	assertError(t, api.Get("/photo/lost"), 404, "not found")
}
