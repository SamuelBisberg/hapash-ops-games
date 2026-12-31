package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "avatars", Run: avatars},
	{Name: "games", Run: games},
}
