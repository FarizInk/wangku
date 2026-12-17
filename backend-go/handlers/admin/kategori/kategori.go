// Package kategori serves the admin's global categories: list, add, rename.
package kategori

import (
	"errors"

	"go.laravel.com/web"

	"app/categories"
	"app/handlers/admin"
	"app/models"
)

// Page is the data of the admin.kategori view.
type Page struct {
	Shell   admin.Shell
	Out, In []categories.Category
}

func Index(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	out, err := globals(r, userID, "out")
	if err != nil {
		return web.Fail(err)
	}
	in, err := globals(r, userID, "in")
	if err != nil {
		return web.Fail(err)
	}

	return web.View("admin.kategori", Page{
		Shell: admin.NewShell(r, "kategori", "Global categories", "Available to all users in the picker."),
		Out:   out,
		In:    in,
	})
}

// Store adds a global category. Anything but "in" is an expense category.
func Store(r *web.Request) *web.Response {
	arah := "out"
	if r.FormValue("arah") == "in" {
		arah = "in"
	}
	err := categories.CreateGlobal(r, models.CurrentUser(r).ID, arah, r.FormValue("nama"))
	if errors.Is(err, categories.ErrExists) {
		return admin.Failed("Category already exists.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/kategori?ok=kategori-ditambah")
}

// Update renames a global category.
func Update(r *web.Request) *web.Response {
	err := categories.RenameGlobal(r, r.PathValue("id"), r.FormValue("nama"))
	switch {
	case errors.Is(err, categories.ErrExists):
		return admin.Failed("Category already exists.")
	case errors.Is(err, categories.ErrNotGlobal):
		return admin.Failed("Only global categories can be renamed.")
	case err != nil:
		return web.Fail(err)
	}

	return web.Redirect("/admin/kategori?ok=kategori-dinama")
}

func globals(r *web.Request, userID, arah string) ([]categories.Category, error) {
	all, err := categories.List(r, userID, &arah)
	if err != nil {
		return nil, err
	}
	var out []categories.Category
	for _, c := range all {
		if !c.Mine {
			out = append(out, c)
		}
	}

	return out, nil
}
