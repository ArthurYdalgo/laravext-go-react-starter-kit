package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/arthurydalgo/laravext-go"

	"app/handlers/passwordconfirmation"
	"app/handlers/passwords"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings/password"
	"app/handlers/settings/profile"
	"app/handlers/users"
	"app/handlers/verification"
	"app/resources"
)

func Web(route *routing.Router, cfg *config.Config) {
	pages := resources.Laravext
	guest := route.Middleware(auth.RedirectIfAuthenticated{})
	authenticated := route.Middleware(auth.Authenticate{})

	// Pages
	route.Get("/", page).Name("home")
	pages.Routes(route, laravext.Only("/forgot-password"))

	pages.Routes(guest, laravext.Only("/login", "/register"), laravext.Handle("/login", sessions.Create))
	guest.Get("/reset-password/{token}", page).Name("password.reset")

	authenticated.Redirect("/settings", "/settings/profile")
	pages.Routes(authenticated, laravext.Only("/dashboard", "/settings"), laravext.Handle("/settings/profile", profile.Edit))
	authenticated.Get("/confirm-password", page).Name("password.confirm")
	authenticated.Get("/verify-email", verification.Notice).Name("verification.notice")
	authenticated.Get("/verify-email/{id}/{hash}", verification.Verify).Name("verification.verify").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

	// The JSON endpoints the pages call. They live on the web group, under
	// /api, so they share the session.
	guest.Prefix("/api").Group(func(route *routing.Router) {
		route.Post("/login", sessions.Store)
		route.Post("/register", registrations.Store)
		route.Post("/forgot-password", passwords.SendResetLink)
		route.Post("/reset-password", passwords.Reset).Name("password.store")
	})

	authenticated.Prefix("/api").Group(func(route *routing.Router) {
		route.Get("/user", users.Show)
		route.Post("/logout", sessions.Destroy)

		route.Patch("/settings/profile", profile.Update)
		route.Delete("/settings/profile", profile.Destroy)
		route.Put("/settings/password", password.Update)

		route.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Post("/confirm-password", passwordconfirmation.Store)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})

	named = route
}

// page renders the nexus page with the route's URI.
func page(*web.Request) *web.Response {
	return laravext.Render(nil)
}
