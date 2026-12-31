package actions

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// HubGame is a Game as its card on the Hub shows it.
type HubGame struct {
	models.Game
	// PictureURL is nil for a Game with no picture.
	PictureURL *string `json:"picture_url"`
}

// HubGames lists the Games for the Hub, the playable ones first.
func HubGames(ctx context.Context) ([]HubGame, error) {
	query := model.Query[models.Game]().OrderByDesc("playable").OrderBy("id")
	if !services.From(ctx).Sockets {
		query = query.WhereEq("requires_sockets", false)
	}
	games, err := query.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the Games: %w", err)
	}
	pictures, err := gamePictures(ctx, games)
	if err != nil {
		return nil, err
	}

	listed := []HubGame{}
	for _, game := range games {
		entry := HubGame{Game: game}
		if url, ok := pictures[strconv.FormatInt(game.ID, 10)]; ok {
			entry.PictureURL = &url
		}
		listed = append(listed, entry)
	}

	return listed, nil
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
