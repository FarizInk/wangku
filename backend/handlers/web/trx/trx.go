// Package trx serves the web transaction form and the delete button: the
// /baru and /trx routes of backend/src/routes/web.tsx.
package trx

import (
	"errors"
	"net/http"
	"net/url"

	"go.laravel.com/head"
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

// CreateProps are the Trx/Create page's props.
type CreateProps struct{ Slip }

// Component names the page file.
func (CreateProps) Component() string { return "Trx/Create" }

// EditProps are the Trx/Edit page's props: the slip plus the transaction's
// id, which the delete button posts to.
type EditProps struct {
	Slip
	ID string `json:"id"`
}

// Component names the page file.
func (EditProps) Component() string { return "Trx/Edit" }

func Create(r *web.Request) *web.Response {
	form, err := NewForm(r, models.CurrentUser(r).ID, "/trx", nil)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Record"})

	return inertia.RenderPage(CreateProps{form.Slip("Save")})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	in, err := readForm(r, user.ID, str.UUID())
	if rejected, ok := errors.AsType[*invalidError](err); ok {
		return reject(r, rejected.field, rejected.msg, &Link{Href: "/baru", Label: "try again"})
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

	head.Merge(r, head.Head{Title: "Edit entry"})

	return inertia.RenderPage(EditProps{Slip: form.Slip("Save changes"), ID: tx.ID})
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
		return reject(r, rejected.field, rejected.msg, nil)
	}
	if err != nil {
		return web.Fail(err)
	}

	return save(r, user.ID, in)
}

// Destroy soft-deletes the user's transaction; another user's or an unknown
// id changes nothing. htmx gets an empty body, which removes the row.
func Destroy(r *web.Request) *web.Response {
	id := r.PathValue("id")
	if _, err := transactions.SoftDelete(r, models.CurrentUser(r).ID, id, clock.ISO(r)); err != nil {
		return web.Fail(err)
	}
	if r.Header.Get("HX-Request") != "" {
		return web.HTML("")
	}
	inertia.Flash(r, "toast", "Entry deleted.")
	// Home deletes by Inertia visit: back to the month it showed. The edit
	// slip can't go back to the entry it just deleted, so it lands on Home.
	if r.Header.Get("X-Inertia") != "" && !fromEditSlip(r, id) {
		return web.Back()
	}

	return web.Redirect("/")
}

// fromEditSlip is whether the request comes from the edit page of the
// transaction.
func fromEditSlip(r *web.Request, id string) bool {
	from, err := url.Parse(r.Header.Get("Referer"))

	return err == nil && from.Path == "/trx/"+id+"/edit"
}

// save upserts like the API does; a write that loses last-write-wins is
// dropped silently, as in Bun.
func save(r *web.Request, userID string, in transactions.Input) *web.Response {
	_, err := transactions.Upsert(r, userID, in)
	if rejected, ok := errors.AsType[*transactions.RejectedError](err); ok {
		return reject(r, rejectedField(rejected), rejectedMessage(rejected), &Link{Href: "/", Label: "back"})
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Entry saved.")

	return web.Redirect("/")
}

// reject answers a save the slip can't take. An Inertia visit goes back to
// the page with the message under its field; a plain form post (the scan
// page, until it moves to Svelte) gets the "Failed to save" page, as before.
func reject(r *web.Request, field, message string, link *Link) *web.Response {
	if r.Header.Get("X-Inertia") == "" {
		return failed(message, link)
	}

	return web.Invalid(field, message)
}

func failed(message string, link *Link) *web.Response {
	return web.View("failed", Failed{Message: message, Link: link}).WithStatus(http.StatusBadRequest)
}

// rejectedField is the slip field a service rejection belongs under; the
// rest show above the Save button, under "form".
func rejectedField(err *transactions.RejectedError) string {
	switch err {
	case transactions.ErrInvalidPhoto:
		return "photo"
	case transactions.ErrInvalidCategory:
		return "kategori"
	}

	return "form"
}

func rejectedMessage(err *transactions.RejectedError) string {
	switch err {
	case transactions.ErrInvalidPhoto:
		return "The attached receipt photo is not available."
	case transactions.ErrInvalidCategory:
		return "Pick a category from the list."
	}

	return err.Error()
}
