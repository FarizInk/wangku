// Package login serves the web sign-in form, ported from the /login and
// /logout routes of backend/src/routes/web.tsx.
package login

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/loginthrottle"
	"app/models"
)

// Page is the data of the login view.
type Page struct {
	Username string
	Error    string
}

func Create(r *web.Request) *web.Response {
	return web.View("login", Page{})
}

// Store signs the user in. A failure re-renders the form with Bun's message
// and a 401, instead of the framework's redirect-back.
func Store(r *web.Request) *web.Response {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	key := loginthrottle.Key(r, username)

	tooMany, err := loginthrottle.TooMany(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if tooMany {
		return failed(username, "Too many sign-in attempts. Try again in a minute.", http.StatusTooManyRequests)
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

		return failed(username, "Incorrect username or password", http.StatusUnauthorized)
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

func failed(username, message string, status int) *web.Response {
	return web.View("login", Page{Username: username, Error: message}).WithStatus(status)
}
