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
	"app/events"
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
	// Channel is where the Room's screens hear that it has changed, with sockets on.
	Channel  string        `json:"channel"`
	Code     string        `json:"code"`
	Link     string        `json:"link"`
	Game     games.Game    `json:"game"`
	Capacity int           `json:"capacity"`
	Players  []lobbyPlayer `json:"players"`
	// TimeLimit is the seconds each Turn or Round gets, and Penalty what running out costs.
	TimeLimit int           `json:"time_limit"`
	Penalty   games.Penalty `json:"penalty"`
	// Requests are the Join Requests, which only the Host is shown.
	Requests []joinRequest `json:"requests"`
	// Playing is true while a Match is being played.
	Playing bool `json:"playing"`
	// Match is the latest Match, to those who played in it.
	Match *roomMatch `json:"match"`
	// StartRefusal tells the Host why they can't start yet, or is nil.
	StartRefusal *actions.Refusal `json:"start_refusal"`
	// Listed is true while the Hub's Live Now list may show the Room.
	Listed bool `json:"listed"`
	// Games are what the Host can switch the Room to, or nil for anyone else and during a Match.
	Games games.Catalog `json:"games"`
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

type joinRequest struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
}

type lobbyPlayer struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Host     bool   `json:"host"`
	You      bool   `json:"you"`
	Ready    bool   `json:"ready"`
	// Plays is false for those who sit the next Match out, as the Game takes no more.
	Plays bool `json:"plays"`
	// Waits is true for those who aren't in the Match being played.
	Waits bool `json:"waits"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewRoom]()
	if err != nil {
		return web.Fail(err)
	}

	game, err := actions.RoomGame(r, form.Game)
	if err != nil {
		return web.Invalid("game", err.Error())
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
	if err != nil {
		return TurnedAway(err)
	}

	game, _ := services.From(r).Games.Find(room.GameID)
	player := actions.CurrentPlayer(r)
	if !member {
		return outside(r, room, game, player)
	}

	view, err := lobbyOf(r, room, game, player)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("rooms/Show", inertia.Props{"room": view})
}

// outside is the Room to a Player who isn't in it: the wait for the Host to answer
// their Join Request, or else the way in.
func outside(r *web.Request, room models.Room, game games.Game, player actions.Player) *web.Response {
	place, err := actions.PlaceIn(r, room, player)
	if err != nil {
		return web.Fail(err)
	}
	// A member here was let in since FindRoom looked, so their next check finds them.
	if place.Status == models.RoomRequested || place.Status == models.RoomMember {
		return inertia.Render("rooms/Waiting", inertia.Props{
			"channel": events.RoomChannel(room.ID),
			"code":    room.Code,
			"game":    game,
			"request": joinRequest{ID: place.ID, Nickname: place.Nickname},
		})
	}

	// A declined Player is told so, even if the Room has filled up since.
	if place.Status != models.RoomDeclined {
		if err := actions.CheckRoomHasSpace(r, room); err != nil {
			return TurnedAway(err)
		}
	}

	return inertia.Render("rooms/Join", inertia.Props{
		"code":     room.Code,
		"game":     game,
		"nickname": player.Nickname,
		"declined": place.Status == models.RoomDeclined,
	})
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

	match, err := actions.RoomMatch(r, room)
	if err != nil {
		return lobby{}, err
	}

	view := lobby{
		Channel:   events.RoomChannel(room.ID),
		Code:      room.Code,
		Link:      link,
		Game:      game,
		Capacity:  models.RoomCapacity,
		TimeLimit: room.TimeLimit,
		Penalty:   room.Penalty,
		Requests:  []joinRequest{},
	}
	view.Playing = match != nil && match.Status == models.MatchPlaying
	view.Listed = !room.Hidden
	playing, err := actions.Playing(r, game, room, members)
	if err != nil {
		return lobby{}, err
	}
	for _, member := range members {
		seat := actions.Player{UserID: member.UserID, GuestKey: member.GuestKey}
		view.Players = append(view.Players, lobbyPlayer{
			ID:       member.ID,
			Nickname: member.Nickname,
			Host:     room.HostedBy(member),
			You:      player.Is(member),
			Ready:    member.Ready,
			Plays:    slices.ContainsFunc(playing, func(other models.RoomPlayer) bool { return other.ID == member.ID }),
			Waits:    view.Playing && !slices.ContainsFunc(match.Players, seat.Sat),
		})
	}

	if match != nil {
		view.Match, err = matchOf(r, *match, player)
		if err != nil {
			return lobby{}, err
		}
	}

	me := slices.IndexFunc(members, player.Is)
	if me < 0 || !room.HostedBy(members[me]) {
		return view, nil
	}

	requests, err := actions.JoinRequests(r, room)
	if err != nil {
		return lobby{}, err
	}
	for _, request := range requests {
		view.Requests = append(view.Requests, joinRequest{ID: request.ID, Nickname: request.Nickname})
	}

	if !view.Playing {
		view.Games = actions.RoomGames(r)
		if refusal, ok := errors.AsType[actions.Refusal](actions.CheckStart(game, members, playing, room.HostID)); ok {
			view.StartRefusal = &refusal
		}
	}

	return view, nil
}
