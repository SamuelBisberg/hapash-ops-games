package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// announceMany adds numbered Coming soon Games by hand, with nothing but what a row
// needs: made-up-01 and on.
func announceMany(t *testing.T, client *laraveltest.Client, count int) *laraveltest.Client {
	t.Helper()

	for number := 1; number <= count; number++ {
		err := db.Table("games").Insert(client.Context(), db.Values{
			"game_id": fmt.Sprintf("made-up-%02d", number), "name": fmt.Sprintf("Made Up %02d", number),
			"section": "multiplayer",
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	return client
}

// madeUp is the IDs of the numbered Games from one number to another.
func madeUp(from, to int) []string {
	ids := []string{}
	for number := from; number <= to; number++ {
		ids = append(ids, fmt.Sprintf("made-up-%02d", number))
	}

	return ids
}

func TestTheHubListsTwelveGamesAPage(t *testing.T) {
	client := announceMany(t, seededGames(t), 20)

	assertListed(t, client, "", append([]string{
		"memory-match", "tic-tac-toe", "lowest-unique-number", "code-breaker", "chess",
	}, madeUp(1, 7)...)...)
	assertListed(t, client, "page=2", madeUp(8, 19)...)
	assertListed(t, client, "page=3", madeUp(20, 20)...)
}

func TestLaterPagesKeepTheSearchFiltersAndSort(t *testing.T) {
	client := announceMany(t, seededGames(t), 14)
	added := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for number, id := range madeUp(1, 14) {
		changeGame(t, client, id, db.Values{"created_at": added.AddDate(0, 0, number)})
	}
	asked := "q=made&type=multiplayer&sort=newest"

	assertListed(t, client, asked,
		"made-up-14", "made-up-13", "made-up-12", "made-up-11", "made-up-10", "made-up-09",
		"made-up-08", "made-up-07", "made-up-06", "made-up-05", "made-up-04", "made-up-03")
	assertListed(t, client, asked+"&page=2", "made-up-02", "made-up-01")
}

// The Hub stops asking for more once a page says none follows it.
func TestOnlyTheLastPageSaysNoneFollows(t *testing.T) {
	client := announceMany(t, seededGames(t), 8)

	client.Get("/").AssertInertia("Hub").
		AssertProp("games.current_page", 1).
		AssertProp("games.next_page_url", "http://example.com/?page=2")
	client.Get("/?page=2").AssertInertia("Hub").
		AssertProp("games.current_page", 2).
		AssertProp("games.next_page_url", nil)
}
