// Package trx serves the web transaction form and the delete button: the
// /baru and /trx routes of backend/src/routes/web.tsx.
package trx

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/apierr"
	"app/clock"
	"app/models"
	"app/transactions"
)

// Failed is the data of the "Failed to save" page.
type Failed struct {
	Message string
	Link    *Link
}

// Link is a way back from the failed page.
type Link struct {
	Href, Label string
}

func Create(r *web.Request) *web.Response {
	form, err := NewForm(r, models.CurrentUser(r).ID, "/trx", nil)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("form", Page{Title: "Add", Heading: "Add transaction", Form: form})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	in, err := readForm(r, user.ID, str.UUID())
	if rejected, ok := errors.AsType[*invalidError](err); ok {
		return failed(rejected.Error(), &Link{Href: "/baru", Label: "try again"})
	}
	if err != nil {
		return web.Fail(err)
	}

	return save(r, user.ID, in)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tx, err := transactions.Get(r, user.ID, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	if tx == nil {
		return apierr.JSON(http.StatusNotFound, "not found")
	}
	form, err := NewForm(r, user.ID, "/trx/"+tx.ID, tx)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("form", Page{Title: "Edit", Heading: "Edit transaction", Form: form})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tx, err := transactions.Get(r, user.ID, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	if tx == nil {
		return apierr.JSON(http.StatusNotFound, "not found")
	}
	in, err := readForm(r, user.ID, tx.ID)
	if rejected, ok := errors.AsType[*invalidError](err); ok {
		return failed(rejected.Error(), nil)
	}
	if err != nil {
		return web.Fail(err)
	}

	return save(r, user.ID, in)
}

// Destroy soft-deletes the user's transaction; another user's or an unknown
// id changes nothing. htmx gets an empty body, which removes the row.
func Destroy(r *web.Request) *web.Response {
	if _, err := transactions.SoftDelete(r, models.CurrentUser(r).ID, r.PathValue("id"), clock.ISO(r)); err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") != "" {
		return web.HTML("")
	}
	// The Home page deletes by Inertia visit: back to the month it showed.
	if r.Header.Get("X-Inertia") != "" {
		inertia.Flash(r, "toast", "Entry deleted.")
		return web.Back()
	}

	return web.Redirect("/")
}

// save upserts like the API does; a write that loses last-write-wins is
// dropped silently, as in Bun.
func save(r *web.Request, userID string, in transactions.Input) *web.Response {
	_, err := transactions.Upsert(r, userID, in)
	if rejected, ok := errors.AsType[*transactions.RejectedError](err); ok {
		return failed(rejected.Error(), &Link{Href: "/", Label: "back"})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func failed(message string, link *Link) *web.Response {
	return web.View("failed", Failed{Message: message, Link: link}).WithStatus(http.StatusBadRequest)
}
