package actions

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/search"

	"app/models"
	"app/services"
	"app/support/games"
)

const (
	// The Hub filters by numbers of Players between these.
	fewestPlayers = 1
	mostPlayers   = 15
	// HubPageSize is how many Games the Hub loads at a time.
	HubPageSize = 12
)

// HubGame is a Game as its card on the Hub shows it.
type HubGame struct {
	models.Game
	// PictureURL is nil for a Game with no picture.
	PictureURL *string `json:"picture_url"`
}

// HubSort is the order of the Hub's list. The playable Games come first in each.
type HubSort string

const (
	// Popular is the default, so it is left empty and out of the address.
	Popular        HubSort = ""
	Newest         HubSort = "newest"
	RecentlyPlayed HubSort = "recent"
)

// HubQuery is what a Player asks of the Hub's list, as its query string holds it.
type HubQuery struct {
	// Q is what was typed in the search, matched against names and descriptions.
	Q string `json:"q"`
	// Type keeps only the Games of one section, or is empty for both.
	Type games.Section `json:"type"`
	// PlayersFrom and PlayersTo keep only the Games that take some number of Players in that
	// range. Either is 0 when that end is open.
	PlayersFrom int `json:"players_from"`
	PlayersTo   int `json:"players_to"`
	// Length keeps only the Games that last up to that many minutes, or is 0 for any length.
	Length int `json:"length"`
	// Favorites keeps only the Player's Favorites.
	Favorites bool `json:"favorites"`
	// Sort is the order the Games are listed in.
	Sort HubSort `json:"sort"`
}

// Normalized trims the search and puts the default in place of any value the Hub doesn't offer.
// Without an Account there are no Favorites to filter by.
func (q HubQuery) Normalized(account bool) HubQuery {
	q.Q = strings.TrimSpace(q.Q)
	if q.Type != games.SinglePlayer && q.Type != games.Multiplayer {
		q.Type = ""
	}
	// The ends of what is offered narrow nothing, so they are left open.
	if q.PlayersFrom <= fewestPlayers || q.PlayersFrom > mostPlayers {
		q.PlayersFrom = 0
	}
	if q.PlayersTo < fewestPlayers || q.PlayersTo >= mostPlayers {
		q.PlayersTo = 0
	}
	if q.PlayersTo > 0 && q.PlayersFrom > q.PlayersTo {
		q.PlayersFrom, q.PlayersTo = q.PlayersTo, q.PlayersFrom
	}
	if q.Length != 2 && q.Length != 5 {
		q.Length = 0
	}
	if q.Sort != Newest && q.Sort != RecentlyPlayed {
		q.Sort = Popular
	}
	q.Favorites = q.Favorites && account

	return q
}

// HubGames is one page of the Games for the Hub that the query asks for, the playable ones
// first. favorites are the Player's, for a query that asks for only those.
func HubGames(
	ctx context.Context, asked HubQuery, favorites []games.ID, page pagination.Page,
) (*pagination.SimplePaginator[HubGame], error) {
	query := sorted(search.Query[models.Game](asked.Q).OrderByDesc("playable"), asked.Sort)
	if !services.From(ctx).Sockets {
		query = query.WhereEq("requires_sockets", false)
	}
	if asked.Type != "" {
		query = query.WhereEq("section", asked.Type)
	}
	if asked.PlayersFrom > 0 {
		query = query.WhereGe("max_players", asked.PlayersFrom)
	}
	if asked.PlayersTo > 0 {
		query = query.WhereLe("min_players", asked.PlayersTo)
	}
	if asked.Length > 0 {
		// 0 minutes is a length that isn't known.
		query = query.WhereGt("minutes", 0).WhereLe("minutes", asked.Length)
	}
	if asked.Favorites {
		query = query.WhereIn("game_id", favorites)
	}
	found, err := query.SimplePaginate(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("listing the Games: %w", err)
	}
	pictures, err := gamePictures(ctx, found.Items())
	if err != nil {
		return nil, err
	}

	return found.Map(func(game models.Game) HubGame {
		entry := HubGame{Game: game}
		if url, ok := pictures[strconv.FormatInt(game.ID, 10)]; ok {
			entry.PictureURL = &url
		}

		return entry
	}), nil
}

// sorted orders the Games, those that tie by ID so that each keeps its place.
func sorted(query *search.Builder[models.Game], by HubSort) *search.Builder[models.Game] {
	switch by {
	case Newest:
		// Games added together keep their place, the later one first.
		return query.OrderByDesc("created_at").OrderByDesc("id")
	case RecentlyPlayed:
		return query.OrderByDesc("ever_played").OrderByDesc("last_played_at").OrderBy("id")
	default:
		return query.OrderByDesc("times_played").OrderBy("id")
	}
}

// gamePictures maps the Games that have a picture to its URL, by the Game's ID.
func gamePictures(ctx context.Context, games []models.Game) (map[string]string, error) {
	urls := map[string]string{}
	if len(games) == 0 {
		return urls, nil
	}
	owners := make([]any, len(games))
	for i, game := range games {
		owners[i] = strconv.FormatInt(game.ID, 10)
	}
	// Not With("media"), for the reason given in Avatars.
	media, err := model.Query[medialibrary.Media]().
		WhereEq("owner_type", models.Game{}.MorphName()).
		WhereEq("collection_name", models.GamePicture).
		WhereIn("owner_id", owners).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the Games' pictures: %w", err)
	}

	for _, file := range media {
		url, err := medialibrary.From(ctx).URL(ctx, file, "")
		if err != nil {
			return nil, fmt.Errorf("linking to a Game's picture: %w", err)
		}
		urls[file.OwnerID] = url
	}

	return urls, nil
}
