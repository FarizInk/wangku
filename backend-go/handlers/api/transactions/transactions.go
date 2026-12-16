// Package transactions serves the Android client's transaction endpoints
// with the Bun backend's bodies and status codes.
package transactions

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/apierr"
	"app/apiinput"
	"app/models"
	"app/transactions"
)

// Index lists a month's live transactions (?month=YYYY-MM, default the
// current UTC month) with the month's totals.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	query := r.URL.Query()
	month := date.Now(r).UTC().Format("2006-01")
	if query.Has("month") {
		month = query.Get("month")
	}
	list, err := transactions.ListByMonth(r, user.ID, month)
	if err != nil {
		return web.Fail(err)
	}
	summary, err := transactions.MonthSummary(r, user.ID, month)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Transactions []transactions.JSON  `json:"transactions"`
		Summary      transactions.Summary `json:"summary"`
	}{list, summary})
}

// Store upserts the client's transaction (last write wins) and answers the
// stored row, with stale true when the server's copy was newer.
func Store(r *web.Request) *web.Response {
	var rd apiinput.Reader
	in := transactions.ReadInput(&rd, nil, apiinput.Body(r))
	if err := rd.Err(); err != nil {
		return apierr.JSON(http.StatusBadRequest, err.Error())
	}
	user := models.CurrentUser(r)
	result, err := transactions.Upsert(r, user.ID, in)
	if rejected, ok := errors.AsType[*transactions.RejectedError](err); ok {
		return apierr.JSON(http.StatusBadRequest, rejected.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	tx, err := transactions.Get(r, user.ID, in.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Transaction *transactions.JSON `json:"transaction"`
		Stale       bool               `json:"stale"`
	}{tx, result == transactions.Stale})
}

// Show answers one of the user's transactions, tombstones included.
func Show(r *web.Request) *web.Response {
	tx, err := transactions.Get(r, models.CurrentUser(r).ID, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	if tx == nil {
		return apierr.JSON(http.StatusNotFound, "not found")
	}

	return web.JSON(map[string]*transactions.JSON{"transaction": tx})
}

// Destroy soft-deletes the transaction as of the body's updated_at.
func Destroy(r *web.Request) *web.Response {
	var rd apiinput.Reader
	body := rd.Object(nil, apiinput.Body(r))
	updatedAt := rd.NonEmptyString(apiinput.Path{"updated_at"}, apiinput.Field(body, "updated_at"))
	if rd.Err() != nil {
		return apierr.JSON(http.StatusBadRequest, "must be ISO UTC timestamp")
	}
	result, err := transactions.SoftDelete(r, models.CurrentUser(r).ID, r.PathValue("id"), updatedAt)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"stale": result == transactions.Stale})
}
