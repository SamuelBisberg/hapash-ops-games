package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/hub"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/socialregistrations"
	"app/handlers/socialsessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", hub.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register").WithHead(head.Head{Title: "Sign up"})
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login").WithHead(head.Head{Title: "Log in"})
		route.Post("/login", sessions.Store)
		route.Get("/auth/{provider}/redirect", socialsessions.Create)
		route.Get("/auth/{provider}/callback", socialsessions.Store)
		route.Get("/register/social", socialregistrations.Create).Name("register.social").WithHead(head.Head{Title: "Choose your Nickname"})
		route.Post("/register/social", socialregistrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
