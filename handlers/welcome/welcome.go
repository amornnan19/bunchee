package welcome

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Welcome", inertia.Props{})
}
