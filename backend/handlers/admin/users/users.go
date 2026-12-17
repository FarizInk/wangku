// Package users serves the admin's account list and account creation.
package users

import (
	"errors"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
)

// Page is the data of the admin.users view.
type Page struct {
	Shell admin.Shell
	Users []Row
}

// Row is one account in the list.
type Row struct {
	ID       string
	Username string
	Initial  string
	Admin    bool
	Active   bool
	Self     bool
}

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.User]().OrderByDesc("active").OrderBy("username").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	list := make([]Row, len(rows))
	for i, u := range rows {
		list[i] = Row{ID: u.ID, Username: u.Username, Initial: initial(u.Username), Admin: u.Role == "admin", Active: u.IsActive(), Self: u.Username == me.Username}
	}

	return web.View("admin.users", Page{
		Shell: admin.NewShell(r, "users", "Users", "Create accounts, reset passwords, activate or deactivate."),
		Users: list,
	})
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
		return admin.Failed(`username "` + in.Username + `" is already taken`)
	}
	hashed, err := hash.Make(r, in.Password)
	if errors.Is(err, hash.ErrTooLong) {
		return admin.Failed(hash.ErrTooLong.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &models.User{Username: in.Username, Password: hashed, Role: "user"}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/users?ok=user-dibuat")
}

func initial(username string) string {
	for _, first := range username {
		return strings.ToUpper(string(first))
	}

	return ""
}
