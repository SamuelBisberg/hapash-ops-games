// Package avatars holds the pictures a Player can be shown by.
package avatars

import (
	"embed"
	"io/fs"
)

type Avatar struct {
	Slug       string
	Collection string
	Name       string
}

//go:embed pictures/*.jpg
var pictures embed.FS

// Picture opens the file of the Avatar with this slug.
func Picture(slug string) (fs.File, error) {
	return pictures.Open("pictures/" + slug + ".jpg")
}

// All is what the seeder stores.
var All = []Avatar{
	{Slug: "cats-01", Collection: "cats", Name: "Flying cat"},
	{Slug: "cats-02", Collection: "cats", Name: "Smug cat"},
	{Slug: "cats-03", Collection: "cats", Name: "Cat lounging in a basket"},
	{Slug: "cats-04", Collection: "cats", Name: "Roaring calico"},
	{Slug: "cats-05", Collection: "cats", Name: "Laughing cat"},
	{Slug: "cats-06", Collection: "cats", Name: "Cat mid-yawn"},
	{Slug: "cats-07", Collection: "cats", Name: "Calico mid-yawn"},
	{Slug: "cats-08", Collection: "cats", Name: "Lazing tabby"},
	{Slug: "cats-09", Collection: "cats", Name: "Shouting cat"},
	{Slug: "cats-10", Collection: "cats", Name: "Singing cat"},
	{Slug: "dogs-01", Collection: "dogs", Name: "Side-eye dog"},
	{Slug: "dogs-02", Collection: "dogs", Name: "Unimpressed bulldog"},
	{Slug: "dogs-03", Collection: "dogs", Name: "Dog in disguise"},
	{Slug: "dogs-04", Collection: "dogs", Name: "Blissful dog"},
	{Slug: "dogs-05", Collection: "dogs", Name: "Startled puppy"},
	{Slug: "dogs-06", Collection: "dogs", Name: "Grinning dog"},
	{Slug: "dogs-07", Collection: "dogs", Name: "Thoughtful spaniel"},
	{Slug: "dogs-08", Collection: "dogs", Name: "Tongue-out dog"},
	{Slug: "dogs-09", Collection: "dogs", Name: "Wrapped-up pug"},
	{Slug: "dogs-10", Collection: "dogs", Name: "Pug in a blanket"},
	{Slug: "dogs-11", Collection: "dogs", Name: "Party pug"},
	{Slug: "dogs-12", Collection: "dogs", Name: "Brooding pug"},
	{Slug: "wild-01", Collection: "wild", Name: "Staring orangutan"},
	{Slug: "wild-02", Collection: "wild", Name: "Snoozing baboon"},
	{Slug: "wild-03", Collection: "wild", Name: "Smiling alpaca"},
	{Slug: "wild-04", Collection: "wild", Name: "Llama"},
	{Slug: "wild-05", Collection: "wild", Name: "Barn owl"},
	{Slug: "wild-06", Collection: "wild", Name: "Glaring owl"},
	{Slug: "wild-07", Collection: "wild", Name: "Stern eagle owl"},
	{Slug: "wild-08", Collection: "wild", Name: "Surprised owlet"},
	{Slug: "wild-09", Collection: "wild", Name: "Hanging sloth"},
	{Slug: "wild-10", Collection: "wild", Name: "Yawning lion"},
	{Slug: "wild-11", Collection: "wild", Name: "Roaring leopard"},
	{Slug: "wild-12", Collection: "wild", Name: "Tiger licking its lips"},
}
