package models

import (
	"time"

	"github.com/spatie/laravel-medialibrary-go"
)

// Avatar is one picture of the set a Player chooses from. Its Slug is stored wherever a
// Player's choice is, so it is never renamed or reused.
// AvatarPicture is the media collection that holds an Avatar's one file.
const AvatarPicture = "picture"

type Avatar struct {
	ID         int64     `json:"-"`
	Slug       string    `json:"slug"`
	Collection string    `json:"collection"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`

	Media []medialibrary.Media `json:"-" model:"morph_many,name=owner"`
}

func (Avatar) MorphName() string {
	return "avatar"
}
