package rooms

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/services"
	"app/support/games"
	"app/support/guest"
)

type NewRoom struct {
	Game games.ID `json:"game"`
	// Nickname is what a Guest asks to be called. An Account uses its own.
	Nickname string `json:"nickname"`
}

func (f *NewRoom) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Game, rule.Required),
		rules.GuestNickname(r, &f.Nickname),
	), nil
}

type lobby struct {
	Code     string        `json:"code"`
	Link     string        `json:"link"`
	Game     games.Game    `json:"game"`
	Capacity int           `json:"capacity"`
	Players  []lobbyPlayer `json:"players"`
}

type lobbyPlayer struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Host     bool   `json:"host"`
	You      bool   `json:"you"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewRoom]()
	if err != nil {
		return web.Fail(err)
	}

	game, ok := services.From(r).OfferedGames().Find(form.Game)
	if !ok || !game.Playable || game.Section != games.Multiplayer {
		return web.Invalid("game", "This Game can't be played in a Room.")
	}

	host := actions.CurrentPlayer(r)
	if host.UserID == nil {
		host.Nickname = form.Nickname
	}

	room, err := actions.OpenRoom(r, game.ID, host)
	if err != nil {
		return web.Fail(err)
	}
	if host.UserID == nil {
		guest.RememberNickname(r, host.Nickname)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}

// Show is the Lobby to the Players in the Room, and the way in to everyone else.
func Show(r *web.Request) *web.Response {
	room, member, err := actions.FindRoom(r, r.PathValue("code"))
	if err == nil && !member {
		err = actions.CheckRoomHasSpace(r, room)
	}
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.RedirectRoute("home").WithError("code", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	game, _ := services.From(r).Games.Find(room.GameID)
	player := actions.CurrentPlayer(r)
	if !member {
		return inertia.Render("rooms/Join", inertia.Props{"code": room.Code, "game": game, "nickname": player.Nickname})
	}

	view, err := lobbyOf(r, room, game, player)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("rooms/Show", inertia.Props{"room": view})
}

func lobbyOf(r *web.Request, room models.Room, game games.Game, player actions.Player) (lobby, error) {
	link, err := urls.Route(r, "rooms.show", room.Code)
	if err != nil {
		return lobby{}, err
	}

	members, err := actions.RoomPlayers(r, room)
	if err != nil {
		return lobby{}, err
	}

	view := lobby{Code: room.Code, Link: link, Game: game, Capacity: models.RoomCapacity}
	for _, member := range members {
		view.Players = append(view.Players, lobbyPlayer{
			ID:       member.ID,
			Nickname: member.Nickname,
			Host:     room.HostID != nil && *room.HostID == member.ID,
			You:      player.Is(member),
		})
	}

	return view, nil
}
