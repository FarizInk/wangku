// Package categories serves the Android client's category endpoints with
// the Bun backend's bodies and status codes.
package categories

import (
	"net/http"

	"go.laravel.com/web"

	"app/apierr"
	"app/apiinput"
	"app/categories"
	"app/models"
)

// Index lists the categories of ?arah (anything but "in" means "out").
func Index(r *web.Request) *web.Response {
	arah := "out"
	if r.URL.Query().Get("arah") == "in" {
		arah = "in"
	}
	list, err := categories.List(r, models.CurrentUser(r).ID, &arah)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]categories.Category{"categories": list})
}

// Store creates one of the user's own categories.
func Store(r *web.Request) *web.Response {
	var rd apiinput.Reader
	body := rd.Object(nil, apiinput.Body(r))
	arah := rd.Enum(apiinput.Path{"arah"}, apiinput.Field(body, "arah"), "in", "out")
	nama := rd.NonEmptyString(apiinput.Path{"nama"}, apiinput.Field(body, "nama"))
	if err := rd.Err(); err != nil {
		return apierr.JSON(http.StatusBadRequest, err.Error())
	}
	category, err := categories.CreateForUser(r, models.CurrentUser(r).ID, arah, nama)
	if err != nil {
		// Bun answered every failure here as a duplicate.
		return apierr.JSON(http.StatusBadRequest, "category already exists")
	}

	return web.JSON(map[string]categories.Category{"category": category})
}
