package actions

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/games"
	"app/support/guest"
)

// Refusal is why a Player can't get into a Room, or do something in it, in words for that Player.
type Refusal string

func (r Refusal) Error() string { return string(r) }

const (
	NoSuchRoom     Refusal = "There is no Room with this code."
	RoomClosed     Refusal = "This Room is closed."
	RoomFull       Refusal = "This Room is full."
	NicknameInRoom Refusal = "Someone in this Room already has this Nickname."
	RemovedPlayer  Refusal = "The Host removed you from this Room."
	HostRemoves    Refusal = "Only the Host can remove Players."
	NeedsSockets   Refusal = "This Game needs live updates, which are switched off."
)

// Without 0, O, 1, I and L, which are read for one another.
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// Wrong codes are counted by network, and an office shares one.
var wrongCodes = rate.PerMinute(20)

// Player is who a request comes from: an Account, or else a browser's Guest key.
type Player struct {
	UserID   *int64
	GuestKey *string
	// Nickname is empty for a Guest who hasn't given one yet.
	Nickname string `json:"nickname"`
}

func CurrentPlayer(r *web.Request) Player {
	if user := models.CurrentUser(r); user != nil {
		return Player{UserID: &user.ID, Nickname: user.Name}
	}

	return Player{GuestKey: new(guest.Key(r)), Nickname: guest.Nickname(r)}
}

// OpenRoom makes a Room for game with host as its Host.
func OpenRoom(ctx context.Context, game games.Game, host Player) (models.Room, error) {
	var room models.Room
	var err error

	// Another Room may have the code already, so try a few.
	for range 5 {
		err = db.Transaction(ctx, func(ctx context.Context) error {
			room = models.Room{
				Code:           newCode(),
				GameID:         game.ID,
				TimeLimit:      games.DefaultTimeLimit,
				Penalty:        game.DefaultPenalty,
				LastActivityAt: date.Now(ctx),
			}
			if err := model.Create(ctx, &room); err != nil {
				return err
			}

			seated, err := seat(ctx, room, host, models.RoomMember)
			if err != nil {
				return err
			}

			return model.Update(ctx, &room, db.Values{"host_id": seated.ID})
		})
		if !db.IsUniqueViolation(err) {
			break
		}
	}
	if err != nil {
		return models.Room{}, fmt.Errorf("opening a Room: %w", err)
	}

	return room, nil
}

// FindRoom looks up the open Room with a code, in any case, brought up to date, and
// reports whether the Player is in it, which checks them in. Whoever isn't is slowed
// down after too many codes that don't exist.
func FindRoom(r *web.Request, code string) (room models.Room, member bool, err error) {
	room, err = model.Query[models.Room]().
		WhereEq("code", strings.ToUpper(code)).
		// The open Room, or else the last to have had the code.
		OrderByRaw("closed_at desc nulls first").
		First(r)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		return models.Room{}, false, fmt.Errorf("finding a Room: %w", err)
	}

	if !missing && room.ClosedAt == nil {
		if err := bringUpToDate(r, &room); err != nil {
			return models.Room{}, false, err
		}
	}

	if !missing && room.ClosedAt == nil && offered(r, room) {
		player := CurrentPlayer(r)
		status, err := checkIn(r, room, player)
		if err != nil {
			return room, false, err
		}
		if status == models.RoomRequested {
			// They had the code right when they asked.
			return room, false, nil
		}
		if status == models.RoomMember {
			// Check-ins are GETs, so a Player who sends anything else is doing something.
			if r.Method != http.MethodGet {
				err = noteActivity(r, &room)
			}

			return room, true, err
		}
		if err := refuseRemoved(r, room, player); err != nil {
			return models.Room{}, false, err
		}
	}

	// Checked for right codes too, so that being slowed down tells a guesser nothing.
	key := "wrong-room-codes:" + r.IPNetwork()
	if _, err := rate.Check(r, key, wrongCodes); err != nil {
		return models.Room{}, false, slowedDown(err)
	}

	switch {
	case missing:
		if err := rate.Hit(r, key, wrongCodes); err != nil {
			return models.Room{}, false, fmt.Errorf("counting a wrong code: %w", err)
		}

		return models.Room{}, false, NoSuchRoom
	case room.ClosedAt != nil:
		return models.Room{}, false, RoomClosed
	case !offered(r, room):
		return models.Room{}, false, NeedsSockets
	}

	return room, false, nil
}

// JoinRoom gives player a place in room, unless they have one already. While a
// Match is being played it asks the Host for one instead, with a Join Request.
func JoinRoom(ctx context.Context, room models.Room, player Player) error {
	return arrive(ctx, room, player, statusOnArrival)
}

// arrive brings player to room, as what statusFor makes of them there, or not at all
// if it refuses them.
func arrive(
	ctx context.Context,
	room models.Room,
	player Player,
	statusFor func(context.Context, models.Room) (models.RoomPlayerStatus, error),
) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// The lock makes Players who arrive at once take their places one at a time.
		locked, err := lockRoom(ctx, room.ID)
		if err != nil {
			return err
		}
		if locked.ClosedAt != nil {
			return RoomClosed
		}
		if !offered(ctx, locked) {
			return NeedsSockets
		}

		placed, err := placeOf(locked, player).WhereIn("status", inOrWaiting).Exists(ctx)
		if err != nil || placed {
			return err
		}
		status, err := statusFor(ctx, locked)
		if err != nil {
			return err
		}
		if err := refuseRemoved(ctx, locked, player); err != nil {
			return err
		}
		if err := CheckRoomHasSpace(ctx, locked); err != nil {
			return err
		}

		// Those waiting hold theirs too, so that letting one in can't make a pair.
		taken, err := model.Query[models.RoomPlayer]().
			WhereEq("room_id", locked.ID).
			WhereIn("status", inOrWaiting).
			WhereRaw("lower(nickname) = lower(?)", player.Nickname).
			Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return NicknameInRoom
		}

		if err := takeSeat(ctx, locked, player, status); err != nil {
			return err
		}
		if err := noteActivity(ctx, &locked); err != nil {
			return err
		}

		// Whoever comes into an emptied Room is its Host.
		if _, err := passOnHost(ctx, &locked); err != nil {
			return err
		}

		return roomChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("joining a Room: %w", err)
	}

	return nil
}

// offered is false for a Room whose Game requires sockets while they are off, which
// can't then be opened.
func offered(ctx context.Context, room models.Room) bool {
	_, ok := services.From(ctx).OfferedGames().Find(room.GameID)

	return ok
}

func CheckRoomHasSpace(ctx context.Context, room models.Room) error {
	count, err := membersOf(room).Count(ctx)
	if err != nil {
		return fmt.Errorf("counting a Room's Players: %w", err)
	}
	if count >= models.RoomCapacity {
		return RoomFull
	}

	return nil
}

// PlaceIn is the Player's row in room, or the zero value if they never had one.
func PlaceIn(ctx context.Context, room models.Room, player Player) (models.RoomPlayer, error) {
	place, err := placeOf(room, player).First(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.RoomPlayer{}, fmt.Errorf("finding a Player's place in a Room: %w", err)
	}

	return place, nil
}

// RoomPlayers lists who is in room, the longest there first.
func RoomPlayers(ctx context.Context, room models.Room) ([]models.RoomPlayer, error) {
	players, err := membersOf(room).OrderBy("joined_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing a Room's Players: %w", err)
	}

	return players, nil
}

// Is reports whether seated is the place of player.
func (p Player) Is(seated models.RoomPlayer) bool {
	if p.UserID != nil {
		return seated.UserID != nil && *seated.UserID == *p.UserID
	}

	return p.GuestKey != nil && seated.GuestKey != nil && *seated.GuestKey == *p.GuestKey
}

// Sat reports whether seated is the place of player at a Match.
func (p Player) Sat(seated models.MatchPlayer) bool {
	if p.UserID != nil {
		return seated.UserID != nil && *seated.UserID == *p.UserID
	}

	return p.GuestKey != nil && seated.GuestKey != nil && *seated.GuestKey == *p.GuestKey
}

// in is the place of player among those seated.
func (p Player) in(seated []models.RoomPlayer) (models.RoomPlayer, bool) {
	i := slices.IndexFunc(seated, p.Is)
	if i < 0 {
		return models.RoomPlayer{}, false
	}

	return seated[i], true
}

func membersOf(room models.Room) *model.Builder[models.RoomPlayer] {
	return model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID).WhereEq("status", models.RoomMember)
}

func inRoom(ctx context.Context, room models.Room, player Player) (bool, error) {
	query := membersOf(room)
	if player.UserID != nil {
		query = query.WhereEq("user_id", *player.UserID)
	} else {
		query = query.WhereEq("guest_key", *player.GuestKey)
	}

	found, err := query.Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("looking for a Player in a Room: %w", err)
	}

	return found, nil
}

func lockRoom(ctx context.Context, id int64) (models.Room, error) {
	return model.Query[models.Room]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// takeSeat gives a Player who was in the Room before their row back, and anyone else a new one.
func takeSeat(ctx context.Context, room models.Room, player Player, status models.RoomPlayerStatus) error {
	returned, err := placeOf(room, player).Update(ctx, db.Values{
		"nickname":     player.Nickname,
		"status":       status,
		"ready":        false,
		"picked":       nil,
		"joined_at":    date.Now(ctx),
		"last_seen_at": date.Now(ctx),
	})
	if err != nil || returned > 0 {
		return err
	}

	_, err = seat(ctx, room, player, status)

	return err
}

func seat(ctx context.Context, room models.Room, player Player, status models.RoomPlayerStatus) (models.RoomPlayer, error) {
	seated := models.RoomPlayer{
		RoomID:     room.ID,
		UserID:     player.UserID,
		GuestKey:   player.GuestKey,
		Nickname:   player.Nickname,
		Status:     status,
		JoinedAt:   date.Now(ctx),
		LastSeenAt: date.Now(ctx),
	}

	return seated, model.Create(ctx, &seated)
}

func newCode() string {
	code := make([]byte, 5)
	for i := range code {
		// Reading from crypto/rand never fails.
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		code[i] = codeAlphabet[n.Int64()]
	}

	return string(code)
}

func slowedDown(err error) error {
	tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err)
	if !ok {
		return fmt.Errorf("checking the wrong codes: %w", err)
	}

	seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)

	return Refusal(fmt.Sprintf("Too many wrong codes. Please try again in %d seconds.", seconds))
}
