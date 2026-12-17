// Package login serves the web sign-in form, ported from the /login and
// /logout routes of backend/src/routes/web.tsx.
package login

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/loginthrottle"
	"app/models"
)

// Props are the Login page's props: the username a rejected attempt typed,
// so the form comes back filled in. The password never returns.
type Props struct {
	Username string `json:"username,omitempty"`
}

// Component names the page file.
func (Props) Component() string { return "Login" }

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Sign in"})
	old, _ := r.Session().OldInput("username")
	username, _ := old.(string)

	return inertia.RenderPage(Props{Username: username})
}

// credentials is the sign-in form. The Inertia client posts it as JSON, a
// plain form as urlencoded; Bind reads both.
type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Store signs the user in. A failure goes back to the form with Bun's
// message on the username field.
func Store(r *web.Request) *web.Response {
	in, err := r.Bind[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	username := strings.TrimSpace(in.Username)
	password := in.Password
	key := loginthrottle.Key(r, username)

	tooMany, err := loginthrottle.TooMany(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if tooMany {
		return web.Invalid("username", "Too many sign-in attempts. Try again in a minute.")
	}

	var user *models.User
	if username != "" && password != "" {
		var err error
		if user, err = auth.Validate[models.User](r, username, password); err != nil {
			return web.Fail(err)
		}
	}
	if user == nil {
		if err := loginthrottle.Failed(r, key); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("username", "Incorrect username or password")
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	if err := loginthrottle.Succeeded(r, key); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

// Destroy logs out; a guest is simply sent to the form, as in Bun.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/login")
}
