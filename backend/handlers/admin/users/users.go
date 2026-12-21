// Package users serves the admin's account list and account creation.
package users

import (
	"errors"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
)

// Row is one account in the ledger.
type Row struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Initial  string `json:"initial"`
	Admin    bool   `json:"admin"`
	Active   bool   `json:"active"`
	Self     bool   `json:"self"`
}

// Props are the Admin/Users page's props.
type Props struct {
	Users []Row `json:"users"`
}

// Component names the page file.
func (Props) Component() string { return "Admin/Users" }

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Users"})
	rows, err := model.Query[models.User]().OrderByDesc("active").OrderBy("username").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	list := make([]Row, len(rows))
	for i, u := range rows {
		list[i] = Row{ID: u.ID, Username: u.Username, Initial: initial(u.Username), Admin: u.Role == "admin", Active: u.IsActive(), Self: u.Username == me.Username}
	}

	return inertia.RenderPage(Props{Users: list})
}

type newUser struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Store creates a member. Like Bun, the username is taken as typed.
func Store(r *web.Request) *web.Response {
	in, err := r.Bind[newUser]()
	if err != nil {
		return web.Fail(err)
	}
	taken, err := model.Query[models.User]().WhereEq("username", in.Username).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("username", `username "`+in.Username+`" is already taken`)
	}
	if admin.TooShort(in.Password) {
		return web.Invalid("password", admin.ShortPassword)
	}
	hashed, err := hash.Make(r, in.Password)
	if errors.Is(err, hash.ErrTooLong) {
		return web.Invalid("password", hash.ErrTooLong.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &models.User{Username: in.Username, Password: hashed, Role: "user"}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User created.")

	return web.Redirect("/admin/users")
}

func initial(username string) string {
	for _, first := range username {
		return strings.ToUpper(string(first))
	}

	return ""
}
