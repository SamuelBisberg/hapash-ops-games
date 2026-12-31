package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/support/games"
	"app/tests"
)

// withAnUnshuffledDeck lays Memory Match out in order, so cards 0 and 1 are a pair,
// as are 2 and 3, and so on.
func withAnUnshuffledDeck(client *laraveltest.Client) *laraveltest.Client {
	catalog := slices.Clone(games.All)
	i := slices.IndexFunc(catalog, func(g games.Game) bool { return g.ID == games.MemoryMatch })
	catalog[i].Rules = games.MemoryMatchRules{Shuffle: func([]int) {}}
	services.From(client.Context()).Games = catalog

	return client
}

func sixteenHiddenCards() []map[string]any {
	return slices.Repeat([]map[string]any{{"face": nil, "matched": false}}, 16)
}

func TestAGuestWithoutANicknameStartsAMemoryMatch(t *testing.T) {
	client := tests.New(t)

	client.Get("/memory-match").AssertInertia("MemoryMatch").AssertProp("match", nil)

	client.Post("/memory-match", nil).AssertRedirectToRoute("memory-match")

	client.Get("/memory-match").
		AssertProp("match.board.cards", sixteenHiddenCards()).
		AssertProp("match.board.moves", 0).
		AssertProp("match.finished", false)
}

// playingMemoryMatch is a client whose Player has just started a Match on an unshuffled deck.
func playingMemoryMatch(t *testing.T) *laraveltest.Client {
	client := withAnUnshuffledDeck(tests.New(t))
	client.Post("/memory-match", nil).AssertRedirectToRoute("memory-match")

	return client
}

func flip(client *laraveltest.Client, card int) *webtest.Response {
	return client.From("/memory-match").Post("/memory-match/flips", url.Values{"card": {strconv.Itoa(card)}})
}

// faces is a board with the cards listed face up, the matched ones among them marked.
func faces(up map[int]int, matched ...int) []map[string]any {
	cards := sixteenHiddenCards()
	for card := range cards {
		face, isUp := up[card]
		if !isUp {
			continue
		}
		cards[card] = map[string]any{"face": face, "matched": slices.Contains(matched, card)}
	}

	return cards
}

func TestAPairStaysFaceUpAndAMoveIsTwoFlips(t *testing.T) {
	client := playingMemoryMatch(t)

	flip(client, 0).AssertRedirect("/memory-match").AssertValid()
	client.Get("/memory-match").
		AssertProp("match.board.cards", faces(map[int]int{0: 0})).
		AssertProp("match.board.moves", 0)

	flip(client, 1).AssertValid()
	client.Get("/memory-match").
		AssertProp("match.board.cards", faces(map[int]int{0: 0, 1: 0}, 0, 1)).
		AssertProp("match.board.moves", 1)
}

func TestAPairThatDoesNotMatchStaysFaceUpUntilTheNextFlip(t *testing.T) {
	client := playingMemoryMatch(t)

	flip(client, 0)
	flip(client, 2)
	client.Get("/memory-match").
		AssertProp("match.board.cards", faces(map[int]int{0: 0, 2: 1})).
		AssertProp("match.board.moves", 1)

	flip(client, 4)
	client.Get("/memory-match").AssertProp("match.board.cards", faces(map[int]int{4: 2}))
}

func TestFlippingACardThatCannotBeFlippedIsRefused(t *testing.T) {
	for name, attempt := range map[string]struct {
		flipped []int
		card    int
		message string
	}{
		"a matched card":          {[]int{0, 1}, 0, "That card is already face up."},
		"an open card":            {[]int{0}, 0, "That card is already face up."},
		"an unmatched pair":       {[]int{0, 2}, 2, "That card is already face up."},
		"a card past the last":    {nil, 16, "There is no such card."},
		"a card before the first": {nil, -1, "There is no such card."},
	} {
		t.Run(name, func(t *testing.T) {
			client := playingMemoryMatch(t)
			for _, card := range attempt.flipped {
				flip(client, card)
			}
			before := client.Get("/memory-match").Prop[any]("match.board")

			flip(client, attempt.card).AssertRedirect("/memory-match").AssertInvalidMessage("card", attempt.message)

			client.Get("/memory-match").AssertProp("match.board", before)
		})
	}
}

func TestAFlipWithoutACardIsRefused(t *testing.T) {
	client := playingMemoryMatch(t)

	client.Post("/memory-match/flips", url.Values{}).AssertInvalid("card")
}

func TestThereIsNothingToFlipBeforeAMatchIsStarted(t *testing.T) {
	client := tests.New(t)

	flip(client, 0).AssertNotFound()
}

// solve turns up the pairs of an unshuffled deck from the given card on.
func solve(client *laraveltest.Client, from int) {
	for card := from; card < 16; card++ {
		flip(client, card).AssertValid()
	}
}

func TestAFinishedMatchShowsItsMovesAndTimeAndIsRecorded(t *testing.T) {
	client := playingMemoryMatch(t)
	client.Freeze()
	client.Post("/memory-match", nil)

	flip(client, 0)
	flip(client, 2)
	client.Travel(42 * time.Second)
	// Card 0 is still face up, so its partner goes first.
	flip(client, 1)
	flip(client, 0)
	solve(client, 2)
	client.Travel(time.Minute)

	client.Get("/memory-match").
		AssertProp("match.finished", true).
		AssertProp("match.seconds", 42).
		AssertProp("match.board.moves", 9)
	client.AssertDatabaseHas("matches", db.Values{"game_id": "memory-match", "status": "finished"})
	client.AssertDatabaseHas("match_players", db.Values{
		"user_id": nil, "nickname": nil, "seat": 0, "score": 9, "outcome": "won",
	})

	flip(client, 0).AssertInvalidMessage("card", "That Match is over.")
}

func TestTheTimeOfARunningMatchCounts(t *testing.T) {
	client := playingMemoryMatch(t)
	client.Freeze()
	client.Post("/memory-match", nil)

	client.Travel(10 * time.Second)

	client.Get("/memory-match").AssertProp("match.seconds", 10)
}

func TestARefreshShowsTheSameMatch(t *testing.T) {
	client := playingMemoryMatch(t)
	flip(client, 0)

	for range 2 {
		client.Get("/memory-match").AssertProp("match.board.cards", faces(map[int]int{0: 0}))
	}
	client.AssertDatabaseCount("matches", 1)
}

func TestANewMatchAbandonsTheUnfinishedOne(t *testing.T) {
	client := playingMemoryMatch(t)
	flip(client, 0)

	client.Post("/memory-match", nil)

	client.Get("/memory-match").AssertProp("match.board.cards", sixteenHiddenCards())
	client.AssertDatabaseHas("matches", db.Values{"status": "abandoned"})
	client.AssertDatabaseHas("matches", db.Values{"status": "playing"})
	client.AssertDatabaseCount("matches", 2)
}

func TestANewMatchKeepsTheFinishedOne(t *testing.T) {
	client := playingMemoryMatch(t)
	solve(client, 0)

	client.Post("/memory-match", nil)

	client.AssertDatabaseHas("matches", db.Values{"status": "finished"})
	client.AssertDatabaseMissing("matches", db.Values{"status": "abandoned"})
}

func TestAPlayerSeesOnlyTheirOwnMatch(t *testing.T) {
	client := playingMemoryMatch(t)
	flip(client, 0)
	other := client.NewBrowser()

	other.Get("/memory-match").AssertProp("match", nil)
	other.Post("/memory-match", nil)

	client.Get("/memory-match").AssertProp("match.board.cards", faces(map[int]int{0: 0}))
}

func TestAnAccountsMatchFollowsItAndIsRecordedWithItsNickname(t *testing.T) {
	client := withAnUnshuffledDeck(tests.New(t))
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })
	player := client.ActingAs(&user)
	player.Post("/memory-match", nil)
	flip(player, 0)

	client.NewBrowser().ActingAs(&user).Get("/memory-match").
		AssertProp("match.board.cards", faces(map[int]int{0: 0}))

	client.AssertDatabaseHas("match_players", db.Values{"user_id": user.ID, "guest_key": nil, "nickname": "Dana"})
}
