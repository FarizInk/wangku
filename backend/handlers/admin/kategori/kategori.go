// Package kategori serves the admin's global categories: list, add, rename.
package kategori

import (
	"errors"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/categories"
	"app/models"
)

// Row is one global category in a ledger; Hue is its colour slot.
type Row struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Hue  int    `json:"hue"`
}

// Props are the Admin/Categories page's props: the global categories by
// direction.
type Props struct {
	Out []Row `json:"out"`
	In  []Row `json:"in"`
}

// Component names the page file.
func (Props) Component() string { return "Admin/Categories" }

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Categories"})
	userID := models.CurrentUser(r).ID
	hues, err := categories.Hues(r, userID)
	if err != nil {
		return web.Fail(err)
	}
	out, err := globals(r, userID, "out", hues)
	if err != nil {
		return web.Fail(err)
	}
	in, err := globals(r, userID, "in", hues)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(Props{Out: out, In: in})
}

// categoryForm is the add and rename form, posted as JSON by the Inertia
// client.
type categoryForm struct {
	Arah string `json:"arah"`
	Nama string `json:"nama"`
}

// Store adds a global category. Anything but "in" is an expense category.
func Store(r *web.Request) *web.Response {
	in, err := r.Bind[categoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(in.Nama) == "" {
		return web.Invalid("nama", "Enter a category name.")
	}
	arah := "out"
	if in.Arah == "in" {
		arah = "in"
	}
	err = categories.CreateGlobal(r, models.CurrentUser(r).ID, arah, in.Nama)
	if errors.Is(err, categories.ErrExists) {
		return web.Invalid("nama", "Category already exists.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category added.")

	return web.Redirect("/admin/kategori")
}

// Update renames a global category.
func Update(r *web.Request) *web.Response {
	in, err := r.Bind[categoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(in.Nama) == "" {
		return web.Invalid("nama", "Enter a category name.")
	}
	err = categories.RenameGlobal(r, r.PathValue("id"), in.Nama)
	switch {
	case errors.Is(err, categories.ErrExists):
		return web.Invalid("nama", "Category already exists.")
	case errors.Is(err, categories.ErrNotGlobal):
		return web.Invalid("nama", "Only global categories can be renamed.")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category renamed.")

	return web.Redirect("/admin/kategori")
}

func globals(r *web.Request, userID, arah string, hues map[string]int) ([]Row, error) {
	all, err := categories.List(r, userID, &arah)
	if err != nil {
		return nil, err
	}
	out := []Row{}
	for _, c := range all {
		if !c.Mine {
			out = append(out, Row{ID: c.ID, Name: c.Nama, Hue: hues[c.ID]})
		}
	}

	return out, nil
}
