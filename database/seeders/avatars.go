package seeders

import (
	"context"
	"database/sql"
	"errors"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	catalog "app/support/avatars"
)

// avatars can run again, as on each release: it adds the new and renames the changed.
func avatars(ctx context.Context) error {
	for _, picture := range catalog.All {
		existing, err := model.Query[models.Avatar]().WhereEq("slug", picture.Slug).First(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			err = model.Create(ctx, &models.Avatar{Slug: picture.Slug, Collection: picture.Collection, Name: picture.Name})
		case err == nil:
			err = model.Update(ctx, &existing, db.Values{"collection": picture.Collection, "name": picture.Name})
		}
		if err != nil {
			return err
		}
		if err := addPicture(ctx, picture.Slug); err != nil {
			return err
		}
	}

	return nil
}

// addPicture leaves an Avatar that has its picture alone.
func addPicture(ctx context.Context, slug string) error {
	avatar, err := model.Query[models.Avatar]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		return err
	}
	owner, err := medialibrary.OwnerOf(&avatar)
	if err != nil {
		return err
	}
	has, err := medialibrary.From(ctx).HasMedia(ctx, owner, models.AvatarPicture)
	if err != nil || has {
		return err
	}

	file, err := catalog.Picture(slug)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = medialibrary.AddMediaFromStream(ctx, &avatar, slug+".jpg", file).
		ToMediaCollection(ctx, models.AvatarPicture)

	return err
}
