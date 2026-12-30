package rooms

import (
	"errors"
	"slices"

	"go.laravel.com/date"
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
	// TimeLimit is the seconds each Turn or Round gets, and Penalty what running out costs.
	TimeLimit int           `json:"time_limit"`
	Penalty   games.Penalty `json:"penalty"`
	// Playing is true while a Match is being played.
	Playing bool `json:"playing"`
	// Match is the latest Match, to those who played in it.
	Match *roomMatch `json:"match"`
	// StartRefusal tells the Host why they can't start yet, or is nil.
	StartRefusal *actions.Refusal `json:"start_refusal"`
}

type roomMatch struct {
	ID    int64    `json:"id"`
	Game  games.ID `json:"game"`
	Board any      `json:"board"`
	// Step is the Turn or Round being played, which a choice says it was made in.
	Step int `json:"step"`
	// SecondsLeft is how long the Turn or Round still has, or nil once the Match is over.
	SecondsLeft *float64      `json:"seconds_left"`
	Finished    bool          `json:"finished"`
	Players     []matchPlayer `json:"players"`
}

type matchPlayer struct {
	Seat     int            `json:"seat"`
	Nickname *string        `json:"nickname"`
	You      bool           `json:"you"`
	Outcome  *games.Outcome `json:"outcome"`
}

type lobbyPlayer struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Host     bool   `json:"host"`
	You      bool   `json:"you"`
	Ready    bool   `json:"ready"`
	// Plays is false for those who sit the next Match out, as the Game takes no more.
	Plays bool `json:"plays"`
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

	room, err := actions.OpenRoom(r, game, host)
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
	if err != nil {
		return TurnedAway(err)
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

// matchOf is a Match as player sees it, or nil if they didn't play in it.
func matchOf(r *web.Request, match models.Match, player actions.Player) (*roomMatch, error) {
	mine := slices.IndexFunc(match.Players, player.Sat)
	if mine < 0 {
		return nil, nil
	}

	board, step, err := actions.MatchView(r, match, match.Players[mine].Seat)
	if err != nil {
		return nil, err
	}

	shown := &roomMatch{
		ID:       match.ID,
		Game:     match.GameID,
		Board:    board,
		Step:     step,
		Finished: match.Status == models.MatchFinished,
	}
	if match.Deadline != nil {
		shown.SecondsLeft = new(max(match.Deadline.Sub(date.Now(r)).Seconds(), 0))
	}
	for i, seated := range match.Players {
		shown.Players = append(shown.Players, matchPlayer{
			Seat:     seated.Seat,
			Nickname: seated.Nickname,
			You:      i == mine,
			Outcome:  seated.Outcome,
		})
	}

	return shown, nil
}

// TurnedAway sends a Player who can't get into a Room back to the Hub, saying why.
func TurnedAway(err error) *web.Response {
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.RedirectRoute("home").WithError("code", refusal.Error())
	}

	return web.Fail(err)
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

	view := lobby{
		Code:      room.Code,
		Link:      link,
		Game:      game,
		Capacity:  models.RoomCapacity,
		TimeLimit: room.TimeLimit,
		Penalty:   room.Penalty,
	}
	playing := len(actions.Playing(game, members))
	for i, member := range members {
		view.Players = append(view.Players, lobbyPlayer{
			ID:       member.ID,
			Nickname: member.Nickname,
			Host:     room.HostedBy(member),
			You:      player.Is(member),
			Ready:    member.Ready,
			Plays:    i < playing,
		})
	}

	match, err := actions.RoomMatch(r, room)
	if err != nil {
		return lobby{}, err
	}
	view.Playing = match != nil && match.Status == models.MatchPlaying
	if match != nil {
		view.Match, err = matchOf(r, *match, player)
		if err != nil {
			return lobby{}, err
		}
	}

	me := slices.IndexFunc(members, player.Is)
	if !view.Playing && me >= 0 && room.HostID != nil && members[me].ID == *room.HostID {
		if refusal, ok := errors.AsType[actions.Refusal](actions.CheckStart(game, members, room.HostID)); ok {
			view.StartRefusal = &refusal
		}
	}

	return view, nil
}
