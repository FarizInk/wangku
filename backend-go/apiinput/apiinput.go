// Package apiinput checks a decoded JSON body the way the Bun backend's zod
// schemas did, and words the first failure exactly as zod 4 did:
// "<dotted.path>: <message>". The Android client's 400 bodies depend on that
// wording, which the framework's validator (422, its own messages) can't
// produce, so the API handlers read their bodies through a Reader.
package apiinput

import (
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"encoding/json/jsontext"

	"go.laravel.com/web"
)

// Body returns the request's JSON body decoded into maps, slices, strings,
// float64s, bools and nils. A missing or unparsable body is nil, as Hono's
// c.req.json().catch(() => null) made it.
func Body(r *web.Request) any {
	var body any
	if err := r.JSONInto(&body); err != nil {
		return nil
	}

	return body
}

// LenientJSON is /api middleware: a JSON body that doesn't parse reaches the
// handler as JSON null instead of the framework's early 400, so each endpoint
// answers it as Bun did (Bun parsed bodies inside the handler).
type LenientJSON struct{}

func (LenientJSON) Handle(r *web.Request, next web.Next) *web.Response {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if r.Body == nil || r.Body == http.NoBody || (media != "application/json" && !strings.HasSuffix(media, "+json")) {
		return next(r)
	}
	var body jsontext.Value
	err := r.JSONInto(&body)
	if e, ok := errors.AsType[*web.Error](err); ok && e.Status == http.StatusBadRequest {
		r.Body = io.NopCloser(strings.NewReader("null"))
	} else if err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Path locates a value in the body; it prints as zod printed issue paths.
type Path []string

func (p Path) Key(key string) Path { return append(p[:len(p):len(p)], key) }

func (p Path) Index(i int) Path { return p.Key(strconv.Itoa(i)) }

// Error is the first failure a Reader met.
type Error struct {
	Path    Path
	Message string
}

func (e *Error) Error() string { return strings.Join(e.Path, ".") + ": " + e.Message }

// Reader reads values out of a decoded body and keeps the first failure.
// Read fields in the schema's order, so the failure kept is the one zod
// reported first. After a failure the returned values are meaningless.
type Reader struct {
	err     *Error
	aborted bool
}

// Aborted reports whether any failure, not just the first, was a type or
// option mismatch rather than a refinement such as a minimum length. Zod
// calls the former aborting: inside a z.union it hides the member's own
// issues behind "Invalid input".
func (rd *Reader) Aborted() bool { return rd.aborted }

// Err returns the first failure as an *Error, or nil.
func (rd *Reader) Err() error {
	if rd.err == nil {
		return nil
	}

	return rd.err
}

// Fail records a failure at p unless one is already recorded.
func (rd *Reader) Fail(p Path, message string) {
	if rd.err == nil {
		rd.err = &Error{Path: p, Message: message}
	}
}

// missing stands for an absent key, which zod reports as "undefined".
type missing struct{}

// Field returns m[key], or a marker that the key is absent.
func Field(m map[string]any, key string) any {
	if v, ok := m[key]; ok {
		return v
	}

	return missing{}
}

func received(v any) string {
	switch v.(type) {
	case missing:
		return "undefined"
	case nil:
		return "null"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return "unknown"
	}
}

func (rd *Reader) expected(p Path, kind string, v any) {
	rd.aborted = true
	rd.Fail(p, "Invalid input: expected "+kind+", received "+received(v))
}

// Object reads an object; nil when v isn't one.
func (rd *Reader) Object(p Path, v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		rd.expected(p, "object", v)
	}

	return m
}

// Array reads an array.
func (rd *Reader) Array(p Path, v any) []any {
	a, ok := v.([]any)
	if !ok {
		rd.expected(p, "array", v)
	}

	return a
}

// String reads a string (z.string()).
func (rd *Reader) String(p Path, v any) (string, bool) {
	s, ok := v.(string)
	if !ok {
		rd.expected(p, "string", v)
	}

	return s, ok
}

// NonEmptyString reads a string of at least one character (z.string().min(1)).
func (rd *Reader) NonEmptyString(p Path, v any) string {
	s, ok := rd.String(p, v)
	if ok && s == "" {
		rd.Fail(p, "Too small: expected string to have >=1 characters")
	}

	return s
}

// MatchString reads a string matching re, failing with message otherwise
// (z.string().regex(re, message)).
func (rd *Reader) MatchString(p Path, v any, re *regexp.Regexp, message string) string {
	s, ok := rd.String(p, v)
	if ok && !re.MatchString(s) {
		rd.Fail(p, message)
	}

	return s
}

// NullableString reads a string or null (z.string().nullable()).
func (rd *Reader) NullableString(p Path, v any) *string {
	if v == nil {
		return nil
	}
	s, ok := rd.String(p, v)
	if !ok {
		return nil
	}

	return &s
}

// Enum reads one of options (z.enum(options)).
func (rd *Reader) Enum(p Path, v any, options ...string) string {
	s, _ := v.(string)
	for _, o := range options {
		if s == o {
			return s
		}
	}
	rd.aborted = true
	rd.Fail(p, `Invalid option: expected one of "`+strings.Join(options, `"|"`)+`"`)

	return ""
}

// Number reads a number (z.number()).
func (rd *Reader) Number(p Path, v any) (float64, bool) {
	f, ok := v.(float64)
	if !ok {
		rd.expected(p, "number", v)
	}

	return f, ok
}

// maxSafe is JavaScript's Number.MAX_SAFE_INTEGER, the bound of z.int().
const maxSafe = 1<<53 - 1

// Int reads a safe integer (z.number().int()).
func (rd *Reader) Int(p Path, v any) (int64, bool) {
	f, ok := rd.Number(p, v)
	switch {
	case !ok:
		return 0, false
	case f != math.Trunc(f):
		rd.aborted = true
		rd.Fail(p, "Invalid input: expected int, received number")
	case f > maxSafe:
		rd.Fail(p, "Too big: expected int to be <="+strconv.Itoa(maxSafe))
	case f < -maxSafe:
		rd.Fail(p, "Too small: expected int to be >="+strconv.Itoa(-maxSafe))
	default:
		return int64(f), true
	}

	return 0, false
}

// NullableInt reads a safe integer or null (z.number().int().nullable()).
func (rd *Reader) NullableInt(p Path, v any) *int64 {
	if v == nil {
		return nil
	}
	n, ok := rd.Int(p, v)
	if !ok {
		return nil
	}

	return &n
}

// Check fails with message at p when ok is false (a refinement such as
// .nonnegative()).
func (rd *Reader) Check(p Path, ok bool, message string) {
	if !ok {
		rd.Fail(p, message)
	}
}
