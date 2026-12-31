package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/support/avatars"
	"app/tests"
)

// seededAvatars is a browser of an application that has its Avatars.
func seededAvatars(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.FakeDisk("public")).Seed("avatars")
}

func chooseAvatar(player *laraveltest.Client, slug string) *webtest.Response {
	return player.From("/").Put("/avatar", url.Values{"avatar": {slug}})
}

func avatarOf(player *laraveltest.Client) string {
	return player.Get("/").Prop[string]("avatar")
}

func TestEveryAvatarIsSeededWithItsPictureInTheMediaLibrary(t *testing.T) {
	client := seededAvatars(t)

	shown := client.Get("/").Prop[[]map[string]any]("avatars")
	if len(shown) != len(avatars.All) {
		t.Fatalf("want %d Avatars, got %d", len(avatars.All), len(shown))
	}
	for _, avatar := range shown {
		if url, _ := avatar["url"].(string); !strings.HasSuffix(url, "/"+avatar["slug"].(string)+".jpg") {
			t.Errorf("want the URL of the picture, got %v", avatar["url"])
		}
	}
}

func TestSeedingTheAvatarsAgainAddsNothing(t *testing.T) {
	client := seededAvatars(t).Seed("avatars")

	client.AssertDatabaseCount("avatars", len(avatars.All))
	client.AssertDatabaseCount("media", len(avatars.All))
}

func TestAGuestIsGivenAnAvatarForTheSessionAndCanSwapIt(t *testing.T) {
	client := seededAvatars(t)

	given := avatarOf(client)
	if given == "" || avatarOf(client) != given {
		t.Fatalf("want one Avatar, kept, got %q", given)
	}

	chooseAvatar(client, "dogs-02").AssertValid()

	if got := avatarOf(client); got != "dogs-02" {
		t.Errorf("want dogs-02, got %q", got)
	}
}

func TestAnAccountKeepsItsAvatar(t *testing.T) {
	client := seededAvatars(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	chooseAvatar(client, "cats-03").AssertValid()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "avatar": "cats-03"})
}

func TestARequestWithAStaleAccountKeepsTheChosenAvatar(t *testing.T) {
	client := seededAvatars(t)
	user := client.Create(factories.User)
	stale := user
	chooseAvatar(client.ActingAs(&user), "cats-03").AssertValid()

	client.ActingAs(&stale).Get("/").AssertProp("avatar", "cats-03")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "avatar": "cats-03"})
}

func TestAnAvatarThatDoesNotExistIsRefused(t *testing.T) {
	client := seededAvatars(t)

	chooseAvatar(client, "cats-99").AssertInvalid("avatar")
}

func TestARoomShowsEveryPlayersAvatarAndFollowsASwap(t *testing.T) {
	dana := seededAvatars(t)
	chooseAvatar(dana, "cats-01").AssertValid()
	code := createRoom(t, dana, "Dana")

	shown := func() any {
		return dana.Get("/rooms/" + code).Prop[[]map[string]any]("room.players")[0]["avatar"]
	}
	if got := shown(); got != "cats-01" {
		t.Errorf("want cats-01, got %v", got)
	}

	chooseAvatar(dana, "wild-01").AssertValid()

	if got := shown(); got != "wild-01" {
		t.Errorf("want wild-01, got %v", got)
	}
}

func TestSigningUpKeepsTheGuestsAvatarAndOffersTheChoice(t *testing.T) {
	client := seededAvatars(t)
	chooseAvatar(client, "dogs-01").AssertValid()

	client.Post("/register", signup(nil)).AssertRedirectToRoute("home")

	client.AssertDatabaseHas("users", db.Values{"name": "Dana", "avatar": "dogs-01"})
}
