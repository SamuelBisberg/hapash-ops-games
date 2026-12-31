package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/guest"
)

const NoSuchAvatar Refusal = "There is no such Avatar."

type Picture struct {
	models.Avatar
	URL string `json:"url"`
}

func Avatars(ctx context.Context) ([]Picture, error) {
	avatars, err := model.Query[models.Avatar]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the Avatars: %w", err)
	}
	// Not With("media"): the package keeps the owner's ID as text, which PostgreSQL
	// won't compare with the integer IDs that eager loading binds.
	media, err := model.Query[medialibrary.Media]().
		WhereEq("owner_type", models.Avatar{}.MorphName()).
		WhereEq("collection_name", models.AvatarPicture).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the Avatars' pictures: %w", err)
	}

	urls := map[string]string{}
	for _, file := range media {
		url, err := medialibrary.From(ctx).URL(ctx, file, "")
		if err != nil {
			return nil, fmt.Errorf("linking to an Avatar's picture: %w", err)
		}
		urls[file.OwnerID] = url
	}

	pictures := []Picture{}
	for _, avatar := range avatars {
		if url, ok := urls[strconv.FormatInt(avatar.ID, 10)]; ok {
			pictures = append(pictures, Picture{Avatar: avatar, URL: url})
		}
	}

	return pictures, nil
}

// EnsureAvatar gives the current Player a random Avatar if they have none, and returns
// theirs. It is nil only while the Avatars haven't been seeded.
func EnsureAvatar(r *web.Request) (*string, error) {
	user := models.CurrentUser(r)
	if user != nil && user.Avatar != nil {
		return user.Avatar, nil
	}
	if user == nil {
		if slug := guest.Avatar(r); slug != nil {
			return slug, nil
		}
	}

	random, err := model.Query[models.Avatar]().InRandomOrder().First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("picking a random Avatar: %w", err)
	}

	if user == nil {
		guest.RememberAvatar(r, random.Slug)

		return &random.Slug, nil
	}
	// Only into an empty column, as the Account may have chosen one since it was loaded.
	given, err := models.AsLoaded(user).WhereNull("avatar").Update(r, db.Values{"avatar": random.Slug})
	if err != nil {
		return nil, fmt.Errorf("giving an Account its Avatar: %w", err)
	}
	if given == 0 {
		stored, err := model.Query[models.User]().WhereEq("id", user.ID).First(r)
		if err != nil {
			return nil, fmt.Errorf("reading an Account's Avatar: %w", err)
		}
		user.Avatar = stored.Avatar

		return user.Avatar, nil
	}
	user.Avatar = &random.Slug

	return user.Avatar, nil
}

// ChooseAvatar also changes the picture shown in the Rooms the Player is in.
func ChooseAvatar(r *web.Request, slug string) error {
	found, err := model.Query[models.Avatar]().WhereEq("slug", slug).Exists(r)
	if err != nil {
		return fmt.Errorf("looking for an Avatar: %w", err)
	}
	if !found {
		return NoSuchAvatar
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if user := models.CurrentUser(r); user != nil {
			if _, err := models.AsLoaded(user).Update(ctx, db.Values{"avatar": slug}); err != nil {
				return err
			}
			user.Avatar = &slug
		}

		column, value := CurrentPlayer(r).Column()
		places, err := model.Query[models.RoomPlayer]().
			WhereEq(column, value).
			WhereIn("status", inOrWaiting).
			OrderBy("room_id").
			Get(ctx)
		if err != nil {
			return err
		}
		for _, place := range places {
			if err := model.Update(ctx, &place, db.Values{"avatar": slug}); err != nil {
				return err
			}
			if err := lobbyChanged(ctx, place.RoomID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("choosing an Avatar: %w", err)
	}
	if models.CurrentUser(r) == nil {
		guest.RememberAvatar(r, slug)
	}

	return nil
}
