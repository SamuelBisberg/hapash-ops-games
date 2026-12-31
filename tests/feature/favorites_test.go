package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
)

func assertFavorites(client *laraveltest.Client, want ...string) {
	if want == nil {
		want = []string{}
	}
	client.Get("/").AssertOK().AssertProp("favorites", want)
}

// favoritingPlayer is a browser of a Player with an Account.
func favoritingPlayer(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := seededGames(t)
	user := client.Create(factories.User)

	return client.ActingAs(&user)
}

func TestAPlayerAddsAFavorite(t *testing.T) {
	client := favoritingPlayer(t)
	assertFavorites(client)

	client.From("/").Post("/favorites/tic-tac-toe", nil).AssertRedirect("/")

	assertFavorites(client, "tic-tac-toe")
}

func TestAPlayerRemovesAFavorite(t *testing.T) {
	client := favoritingPlayer(t)
	client.Post("/favorites/tic-tac-toe", nil)
	client.Post("/favorites/memory-match", nil)

	client.From("/").Delete("/favorites/tic-tac-toe").AssertRedirect("/")

	assertFavorites(client, "memory-match")
}

func TestAddingAFavoriteTwiceKeepsOne(t *testing.T) {
	client := favoritingPlayer(t)
	client.Post("/favorites/chess", nil)

	client.From("/").Post("/favorites/chess", nil).AssertRedirect("/")

	assertFavorites(client, "chess")
}

func TestOnlyAGameCanBeAFavorite(t *testing.T) {
	client := favoritingPlayer(t)

	client.Post("/favorites/no-such-game", nil).AssertNotFound()

	assertFavorites(client)
}

func TestFavoritesArePrivateToTheirPlayer(t *testing.T) {
	client := favoritingPlayer(t)
	client.Post("/favorites/chess", nil)

	other := client.Create(factories.User)
	client = client.ActingAs(&other)

	assertFavorites(client)
	client.Delete("/favorites/chess")
	client.AssertDatabaseCount("favorites", 1)
}

func TestAGuestCannotAddAFavorite(t *testing.T) {
	client := seededGames(t)

	client.Post("/favorites/chess", nil).AssertRedirectToRoute("login")

	client.AssertDatabaseCount("favorites", 0)
	assertFavorites(client)
}

func TestDeletingAnAccountDeletesItsFavorites(t *testing.T) {
	client := seededGames(t)
	playerWithAnAccount(client)
	client.Post("/login", login(nil))
	client.Post("/favorites/chess", nil)
	client.AssertDatabaseCount("favorites", 1)

	deleteAccount(client, `{"password":"password"}`).AssertGuest()

	client.AssertDatabaseCount("favorites", 0)
}
