package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/avatars"
	"app/handlers/favorites"
	"app/handlers/hub"
	"app/handlers/joinrequests"
	"app/handlers/livejoinrequests"
	"app/handlers/memoryflips"
	"app/handlers/memorymatches"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profiles"
	"app/handlers/registrations"
	"app/handlers/roomchoices"
	"app/handlers/roomentries"
	"app/handlers/roomgames"
	"app/handlers/roomlisting"
	"app/handlers/roommatches"
	"app/handlers/roompicks"
	"app/handlers/roomplayers"
	"app/handlers/roomready"
	"app/handlers/rooms"
	"app/handlers/roomsettings"
	"app/handlers/sessions"
	"app/handlers/socialregistrations"
	"app/handlers/socialsessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", hub.Show).Name("home")

	route.Post("/live/{room}/join-request", livejoinrequests.Store).Name("live.join-request.store")
	route.Get("/live/{room}/join-request", livejoinrequests.Show).Name("live.join-request").WithHead(head.Head{Title: "Room"})
	route.Delete("/live/{room}/join-request", livejoinrequests.Destroy).Name("live.join-request.destroy")
	route.Post("/room-entries", roomentries.Store).Name("rooms.entries.store")
	route.Post("/rooms", rooms.Store).Name("rooms.store")
	route.Get("/rooms/{code}", rooms.Show).Name("rooms.show").WithHead(head.Head{Title: "Room"})
	route.Post("/rooms/{code}/players", roomplayers.Store).Name("rooms.players.store")
	route.Delete("/rooms/{code}/players/{player}", roomplayers.Destroy).Name("rooms.players.destroy")
	route.Put("/rooms/{code}/join-requests/{player}", joinrequests.Update).Name("rooms.join-requests.update")
	route.Delete("/rooms/{code}/join-requests/{player}", joinrequests.Destroy).Name("rooms.join-requests.destroy")
	route.Post("/rooms/{code}/ready", roomready.Store).Name("rooms.ready.store")
	route.Delete("/rooms/{code}/ready", roomready.Destroy).Name("rooms.ready.destroy")
	route.Put("/rooms/{code}/game", roomgames.Update).Name("rooms.game.update")
	route.Put("/rooms/{code}/picks", roompicks.Update).Name("rooms.picks.update")
	route.Put("/rooms/{code}/settings", roomsettings.Update).Name("rooms.settings.update")
	route.Post("/rooms/{code}/matches", roommatches.Store).Name("rooms.matches.store")
	route.Delete("/rooms/{code}/matches", roommatches.Destroy).Name("rooms.matches.destroy")
	route.Post("/rooms/{code}/choices", roomchoices.Store).Name("rooms.choices.store")
	route.Post("/rooms/{code}/listing", roomlisting.Store).Name("rooms.listing.store")
	route.Delete("/rooms/{code}/listing", roomlisting.Destroy).Name("rooms.listing.destroy")

	route.Get("/memory-match", memorymatches.Show).Name("memory-match").WithHead(head.Head{Title: "Memory Match"})
	route.Post("/memory-match", memorymatches.Store)
	route.Delete("/memory-match", memorymatches.Destroy)
	route.Put("/avatar", avatars.Update).Name("avatar.update")
	route.Post("/memory-match/flips", memoryflips.Store)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register").WithHead(head.Head{Title: "Sign up"})
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login").WithHead(head.Head{Title: "Log in"})
		route.Post("/login", sessions.Store)
		route.Get("/auth/{provider}/redirect", socialsessions.Create)
		route.Get("/auth/{provider}/callback", socialsessions.Store)
		route.Get("/register/social", socialregistrations.Create).Name("register.social").WithHead(head.Head{Title: "Choose your Nickname"})
		route.Post("/register/social", socialregistrations.Store)
		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request").WithHead(head.Head{Title: "Forgot password"})
		route.Post("/forgot-password", passwordresetlinks.Store)
		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset").WithHead(head.Head{Title: "Reset password"})
		route.Post("/reset-password", passwordresets.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Patch("/settings/profile", profiles.Update).Name("profile.update")
		route.Put("/settings/password", passwords.Update).Name("password.update")
		route.Delete("/settings/account", accounts.Destroy).Name("account.destroy")
		route.Post("/favorites/{game}", favorites.Store).Name("favorites.store")
		route.Delete("/favorites/{game}", favorites.Destroy).Name("favorites.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
