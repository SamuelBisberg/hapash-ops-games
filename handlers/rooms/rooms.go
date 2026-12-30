package rooms

import (
	"errors"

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

// roomView is the room prop of the Room's page.
type roomView struct {
	// Channel is where the Room's screens hear that it has changed, with sockets on.
	Channel  string       `json:"channel"`
	Code     string       `json:"code"`
	Link     string       `json:"link"`
	Game     games.Game   `json:"game"`
	Capacity int          `json:"capacity"`
	Players  []roomPlayer `json:"players"`
	// TimeLimit is the seconds each Turn or Round gets, and Penalty what running out costs.
	TimeLimit int           `json:"time_limit"`
	Penalty   games.Penalty `json:"penalty"`
	// TimeLimits are those the Host can choose from.
	TimeLimits []int `json:"time_limits"`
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

type roomPlayer struct {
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

// Show is the Room to the Players in it, and the way in to everyone else.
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

	view, err := viewOf(r, room, game, player)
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
		return Waiting(room, game, place, inertia.Props{"code": room.Code})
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
		"lapsed":   place.Status == models.RoomLapsed,
	})
}

// Waiting is the wait for the Host to answer the Join Request that is place. The page
// reaches the Room by what is in props: its code, or its ID for one not to learn the code.
func Waiting(room models.Room, game games.Game, place models.RoomPlayer, props inertia.Props) *web.Response {
	props["channel"] = events.RoomChannel(room.ID)
	props["game"] = game
	props["request"] = joinRequest{ID: place.ID, Nickname: place.Nickname}

	return inertia.Render("rooms/Waiting", props)
}

// TurnedAway sends a Player who can't get into a Room back to the Hub, saying why.
func TurnedAway(err error) *web.Response {
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.RedirectRoute("home").WithError("code", refusal.Error())
	}

	return web.Fail(err)
}

// Answer takes a Player who asked for a change to room back to it, or says on field why
// the change was refused.
func Answer(room models.Room, field string, err error) *web.Response {
	if err != nil {
		return Refused(field, err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}

// Refused says on field why the Player was refused, and fails with any other error.
func Refused(field string, err error) *web.Response {
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid(field, refusal.Error())
	}

	return web.Fail(err)
}

func viewOf(r *web.Request, room models.Room, game games.Game, player actions.Player) (roomView, error) {
	link, err := urls.Route(r, "rooms.show", room.Code)
	if err != nil {
		return roomView{}, err
	}

	seen, err := actions.ViewRoom(r, room, game, player)
	if err != nil {
		return roomView{}, err
	}

	view := roomView{
		Channel:      events.RoomChannel(room.ID),
		Code:         room.Code,
		Link:         link,
		Game:         game,
		Capacity:     models.RoomCapacity,
		TimeLimit:    room.TimeLimit,
		Penalty:      room.Penalty,
		TimeLimits:   games.TimeLimits,
		Requests:     []joinRequest{},
		Playing:      seen.Playing,
		Match:        matchOf(seen.Match),
		StartRefusal: seen.StartRefusal,
		Listed:       !room.Hidden,
		Games:        seen.Games,
	}
	for _, member := range seen.Members {
		view.Players = append(view.Players, roomPlayer{
			ID:       member.Place.ID,
			Nickname: member.Place.Nickname,
			Host:     member.Host,
			You:      member.You,
			Ready:    member.Place.Ready,
			Plays:    member.Plays,
			Waits:    member.Waits,
		})
	}
	for _, request := range seen.Requests {
		view.Requests = append(view.Requests, joinRequest{ID: request.ID, Nickname: request.Nickname})
	}

	return view, nil
}

func matchOf(seat *actions.MatchSeat) *roomMatch {
	if seat == nil {
		return nil
	}

	shown := &roomMatch{
		ID:          seat.Match.ID,
		Game:        seat.Match.GameID,
		Board:       seat.Board,
		Step:        seat.Step,
		SecondsLeft: seat.SecondsLeft,
		Finished:    seat.Match.Status == models.MatchFinished,
	}
	for _, seated := range seat.Match.Players {
		shown.Players = append(shown.Players, matchPlayer{
			Seat:     seated.Seat,
			Nickname: seated.Nickname,
			You:      seated.Seat == seat.Seat,
			Outcome:  seated.Outcome,
		})
	}

	return shown
}
