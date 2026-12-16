// Package sync serves the Android client's offline-first sync endpoints with
// the Bun backend's bodies and status codes.
package sync

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/apierr"
	"app/apiinput"
	"app/clock"
	"app/models"
	"app/transactions"
)

const (
	// maxOps is the most operations one push may carry, and the most
	// transactions one pull answers.
	maxOps = 500
	// errorStatus is the result of an operation the server couldn't apply,
	// such as an upsert naming a photo the user doesn't have.
	errorStatus = "error"
)

// Pull answers the user's transactions, tombstones included, changed after
// ?since= (default: all), oldest change first, at most ?limit= of them
// (default and cap 500), with the server's clock for the client's next pull.
func Pull(r *web.Request) *web.Response {
	query := r.URL.Query()
	limit := float64(maxOps)
	if query.Has("limit") {
		n, ok := jsNumber(query.Get("limit"))
		if !ok || n < 1 {
			return apierr.JSON(http.StatusBadRequest, "must be a number")
		}
		limit = math.Min(math.Floor(n), maxOps)
	}
	list, err := transactions.ChangedSince(r, models.CurrentUser(r).ID, query.Get("since"), int(limit))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Transactions []transactions.JSON `json:"transactions"`
		ServerTime   string              `json:"serverTime"`
	}{list, clock.ISO(r)})
}

// jsNumber reads s as JavaScript's Number(s) does for the values a limit can
// sensibly take: a finite decimal, or a 0x, 0o or 0b integer, around optional
// white space. ok is false for anything that isn't a finite number, where
// Number would give NaN or Infinity; an empty string is 0.
func jsNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, true
	}
	if len(s) > 2 && s[0] == '0' {
		if base := map[byte]int{'x': 16, 'X': 16, 'o': 8, 'O': 8, 'b': 2, 'B': 2}[s[1]]; base != 0 {
			n, err := strconv.ParseUint(s[2:], base, 64)

			return float64(n), err == nil
		}
	}
	// Go also reads "inf", "nan", hex floats and underscores, which Number
	// rejects or treats as non-finite.
	if strings.ContainsAny(s, "_xXpPnN") || strings.HasSuffix(strings.ToLower(s), "inf") {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)

	return n, err == nil && !math.IsInf(n, 0)
}

// Push applies the client's operations in order, each as its own last-write-
// wins write, and answers every operation's outcome: "applied", "stale" or
// "error". One failing operation doesn't stop the rest.
func Push(r *web.Request) *web.Response {
	ops, err := readOps(apiinput.Body(r))
	if err != nil {
		return apierr.JSON(http.StatusBadRequest, err.Error())
	}
	user := models.CurrentUser(r)
	type outcome struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	results := make([]outcome, len(ops))
	for i, op := range ops {
		var result transactions.Result
		var err error
		if op.delete {
			result, err = transactions.SoftDelete(r, user.ID, op.id, op.updatedAt)
		} else {
			result, err = transactions.Upsert(r, user.ID, op.upsert)
		}
		results[i] = outcome{ID: op.id, Status: string(result)}
		if err != nil {
			results[i].Status = errorStatus
		}
	}

	return web.JSON(struct {
		Results    []outcome `json:"results"`
		ServerTime string    `json:"serverTime"`
	}{results, clock.ISO(r)})
}

// op is one push operation: an upsert of a transaction or a delete of an id.
type op struct {
	delete    bool
	id        string
	updatedAt string
	upsert    transactions.Input
}

// readOps reads a push body, failing with the message of the first problem
// Bun's zod schema reported: "<path>: <message>".
func readOps(body any) ([]op, error) {
	var rd apiinput.Reader
	m := rd.Object(nil, body)
	items := rd.Array(apiinput.Path{"ops"}, apiinput.Field(m, "ops"))
	if err := rd.Err(); err != nil {
		return nil, err
	}
	ops := make([]op, len(items))
	for i, item := range items {
		var err error
		if ops[i], err = readOp(apiinput.Path{"ops"}.Index(i), item); err != nil {
			return nil, err
		}
	}
	if len(ops) > maxOps {
		return nil, &apiinput.Error{Path: apiinput.Path{"ops"}, Message: "Too big: expected array to have <=" + strconv.Itoa(maxOps) + " items"}
	}

	return ops, nil
}

// readOp reads one operation. The schema is a union of the upsert and the
// delete shape, so zod reports a field's own message only when every other
// failure was a refinement (an empty string, a bad pattern); a wrong type or
// an unknown "op" is just "Invalid input" at the operation.
func readOp(p apiinput.Path, v any) (op, error) {
	var rd apiinput.Reader
	var o op
	m, _ := v.(map[string]any)
	switch kind, _ := m["op"].(string); kind {
	case "upsert":
		o.upsert = transactions.ReadInput(&rd, p.Key("transaction"), apiinput.Field(m, "transaction"))
		o.id = o.upsert.ID
	case "delete":
		o.delete = true
		o.id = rd.NonEmptyString(p.Key("id"), apiinput.Field(m, "id"))
		o.updatedAt = rd.NonEmptyString(p.Key("updated_at"), apiinput.Field(m, "updated_at"))
	default:
		rd.Fail(p, "Invalid input")
	}
	if err := rd.Err(); err != nil {
		if rd.Aborted() {
			return o, &apiinput.Error{Path: p, Message: "Invalid input"}
		}

		return o, err
	}

	return o, nil
}
