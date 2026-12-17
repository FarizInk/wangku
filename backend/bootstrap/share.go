package bootstrap

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// share adds the props every Inertia page receives. Users have no display
// name, so name repeats the username.
func share(r *web.Request) (inertia.Props, error) {
	var user any
	if u := models.CurrentUser(r.Context()); u != nil {
		user = map[string]any{
			"id":       u.ID,
			"username": u.Username,
			"name":     u.Username,
			"is_admin": u.Role == "admin",
		}
	}

	return inertia.Props{
		"auth":    map[string]any{"user": user},
		"appName": "Wangku",
	}, nil
}
