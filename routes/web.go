package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/hub"
	"app/handlers/profiles"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", hub.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register").WithHead(head.Head{Title: "Sign up"})
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login").WithHead(head.Head{Title: "Log in"})
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Patch("/settings/profile", profiles.Update).Name("profile.update")
		route.Delete("/settings/account", accounts.Destroy).Name("account.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
