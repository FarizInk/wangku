package feature_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
	"app/tests/feature"
)

// golden is one request/response pair recorded from the retired Bun server.
// Bun is gone: the goldens are the Android contract, edited only on purpose.
type golden struct {
	file    string
	Request struct {
		Method    string            `json:"method"`
		Path      string            `json:"path"`
		Headers   map[string]string `json:"headers"`
		Body      *string           `json:"body"`
		Multipart *struct {
			Fields map[string]string `json:"fields"`
			File   *struct {
				Field       string `json:"field"`
				Filename    string `json:"filename"`
				ContentType string `json:"contentType"`
				Base64      string `json:"base64"`
			} `json:"file"`
		} `json:"multipart"`
	} `json:"request"`
	Capture     map[string]string `json:"capture"`
	Status      int               `json:"status"`
	ContentType string            `json:"contentType"`
	Body        json.RawMessage   `json:"body"`
}

// contractUsers mirrors USERS in scripts/contract/record.ts.
var contractUsers = []struct {
	username, password string
	active             bool
}{
	{"alice", "alice-pass-1", true},
	{"bob", "bob-pass-123", false},
	{"carol", "carol-pass-1", true},
}

// contractGoldens is how many request/response pairs were recorded.
const contractGoldens = 127

var placeholder = regexp.MustCompile(`\{\{(\w+)\}\}`)

func loadGoldens(t *testing.T) []golden {
	t.Helper()
	files, err := filepath.Glob("testdata/contract/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no goldens in testdata/contract: %v", err)
	}
	sort.Strings(files)
	// A golden lost from the folder must fail, not shrink the scenario.
	if len(files) != contractGoldens {
		t.Fatalf("%d goldens, want %d", len(files), contractGoldens)
	}
	out := make([]golden, 0, len(files))
	for i, f := range files {
		if want := fmt.Sprintf("%03d-", i+1); !strings.HasPrefix(filepath.Base(f), want) {
			t.Fatalf("%s: want the number %s (no gaps)", filepath.Base(f), want)
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var g golden
		if err := json.Unmarshal(raw, &g); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		g.file = filepath.Base(f)
		out = append(out, g)
	}

	return out
}

// clientValues collects every string the client sends anywhere in the
// scenario: those are never normalised.
func clientValues(t *testing.T, goldens []golden) map[string]bool {
	t.Helper()
	values := map[string]bool{}
	var collect func(v any)
	collect = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for _, item := range v {
				collect(item)
			}
		case []any:
			for _, item := range v {
				collect(item)
			}
		case string:
			values[v] = true
		}
	}
	for _, g := range goldens {
		u, err := url.Parse(g.Request.Path)
		if err != nil {
			t.Fatal(err)
		}
		for _, segment := range strings.Split(u.Path, "/") {
			values[segment] = true
		}
		for _, vs := range u.Query() {
			for _, v := range vs {
				values[v] = true
			}
		}
		if g.Request.Body != nil {
			var body any
			if json.Unmarshal([]byte(*g.Request.Body), &body) == nil {
				collect(body)
			}
		}
	}

	return values
}

// decode reads a JSON body keeping numbers as written; a body that is not
// JSON is kept as text so the comparison shows it.
func decode(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return map[string]any{"$notJSON": string(raw)}
	}

	return v
}

func mediaType(contentType string) string {
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return contentType
	}

	return media
}

func dig(v any, path string) (string, bool) {
	for _, key := range strings.Split(path, ".") {
		switch node := v.(type) {
		case map[string]any:
			v = node[key]
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(node) {
				return "", false
			}
			v = node[i]
		default:
			return "", false
		}
	}
	s, ok := v.(string)

	return s, ok
}

// send replays g's request against the Go app, placeholders filled.
func send(t *testing.T, client *laraveltest.Client, g golden, captures map[string]string) *webtest.Response {
	t.Helper()
	fill := func(s string) string {
		return placeholder.ReplaceAllStringFunc(s, func(m string) string {
			name := placeholder.FindStringSubmatch(m)[1]
			v, ok := captures[name]
			if !ok {
				t.Errorf("%s: no capture named %s", g.file, name)
			}

			return v
		})
	}

	var body io.Reader
	headers := map[string]string{}
	for k, v := range g.Request.Headers {
		headers[k] = fill(v)
	}
	if mp := g.Request.Multipart; mp != nil {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for k, v := range mp.Fields {
			if err := w.WriteField(k, v); err != nil {
				t.Fatal(err)
			}
		}
		if f := mp.File; f != nil {
			content, err := base64.StdEncoding.DecodeString(f.Base64)
			if err != nil {
				t.Fatal(err)
			}
			part, err := w.CreatePart(map[string][]string{
				"Content-Disposition": {`form-data; name="` + f.Field + `"; filename="` + f.Filename + `"`},
				"Content-Type":        {f.ContentType},
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(content); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		body = &buf
		headers["Content-Type"] = w.FormDataContentType()
	} else if g.Request.Body != nil {
		body = strings.NewReader(fill(*g.Request.Body))
	}

	req := httptest.NewRequest(g.Request.Method, fill(g.Request.Path), body)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return client.Do(req)
}

// TestAPIContractMatchesBun replays the requests recorded from the Bun server
// and compares each status, content type and body (generated values
// normalised by position) with what Bun answered.
func TestAPIContractMatchesBun(t *testing.T) {
	goldens := loadGoldens(t)
	client := tests.New(t)
	tests.QuietSeeders(t)
	client.Seed("bootstrap")
	for _, u := range contractUsers {
		user := makeUser(t, client, u.username, u.password)
		if !u.active {
			deactivate(t, client, &user)
		}
	}

	values := clientValues(t, goldens)
	bunNorm, goNorm := feature.NewNormalizer(values), feature.NewNormalizer(values)
	captures := map[string]string{}

	for _, g := range goldens {
		res := send(t, client, g, captures)

		want := decode(g.Body)
		var got any
		switch media := mediaType(g.ContentType); {
		case media == "application/json":
			got = decode([]byte(res.Body))
		case res.Body == "":
			got = nil
		case strings.HasPrefix(media, "text/"):
			got = map[string]any{"$text": res.Body}
		default:
			got = map[string]any{"$base64": base64.StdEncoding.EncodeToString([]byte(res.Body))}
		}

		for name, path := range g.Capture {
			if v, ok := dig(got, path); ok {
				captures[name] = v
			}
		}

		wantN, gotN := bunNorm.Normalize(want), goNorm.Normalize(got)
		if res.Status != g.Status {
			t.Errorf("%s: status = %d, Bun %d", g.file, res.Status, g.Status)
		}
		if g.Body != nil && string(g.Body) != "null" {
			if got, want := mediaType(res.Header.Get("Content-Type")), mediaType(g.ContentType); got != want {
				t.Errorf("%s: content type = %q, Bun %q", g.file, got, want)
			}
		}
		if !reflect.DeepEqual(wantN, gotN) {
			w, _ := json.MarshalIndent(wantN, "", "  ")
			gt, _ := json.MarshalIndent(gotN, "", "  ")
			t.Errorf("%s %s %s: body differs\nGo:  %s\nBun: %s", g.file, g.Request.Method, g.Request.Path, gt, w)
		}
	}
}
