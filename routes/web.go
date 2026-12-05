package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/business"
	"app/handlers/categories"
	"app/handlers/customers"
	"app/handlers/dashboard"
	"app/handlers/documentconversions"
	"app/handlers/documentpdfs"
	"app/handlers/documents"
	"app/handlers/documentvoids"
	"app/handlers/entries"
	"app/handlers/entryattachments"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/summary"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Middleware(middleware.ThrottlePerMinute(10)).Post("/login", sessions.Store)

		route.Get("/register", registrations.Create).Name("register")
		route.Middleware(middleware.ThrottlePerMinute(10)).Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)

		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Resource("customers", routing.Resource{
			Index:   customers.Index,
			Create:  customers.Create,
			Store:   customers.Store,
			Edit:    customers.Edit,
			Update:  customers.Update,
			Destroy: customers.Destroy,
		})

		route.Resource("documents", routing.Resource{
			Index:  documents.Index,
			Create: documents.Create,
			Store:  documents.Store,
			Show:   documents.Show,
			Edit:   documents.Edit,
			Update: documents.Update,
		})
		route.Middleware(middleware.ThrottlePerMinute(30)).Get("/documents/{document}/pdf", documentpdfs.Show)
		route.Post("/documents/{document}/conversion", documentconversions.Store)
		route.Post("/documents/{document}/void", documentvoids.Store)

		route.Resource("categories", routing.Resource{
			Index:   categories.Index,
			Store:   categories.Store,
			Update:  categories.Update,
			Destroy: categories.Destroy,
		})

		route.Resource("entries", routing.Resource{
			Index:   entries.Index,
			Create:  entries.Create,
			Store:   entries.Store,
			Edit:    entries.Edit,
			Update:  entries.Update,
			Destroy: entries.Destroy,
		})

		route.Get("/entries/{entry}/attachment", entryattachments.Show)

		route.Get("/summary", summary.Show).Name("summary")

		route.Singleton("business", routing.Singleton{
			Edit:   business.Edit,
			Update: business.Update,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
