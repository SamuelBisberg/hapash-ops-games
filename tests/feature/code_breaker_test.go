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

	"app/models"
	"app/services"
	"app/support/games"
	"app/tests"
)

// withAKnownCode hides the colours 0, 1, 2 and 3, in that order.
func withAKnownCode(client *laraveltest.Client) *laraveltest.Client {
	catalog := slices.Clone(games.All)
	i := slices.IndexFunc(catalog, func(g games.Game) bool { return g.ID == games.CodeBreaker })
	catalog[i].Rules = knownCode(0, 1, 2, 3)
	services.From(client.Context()).Games = catalog

	return client
}

// playingCodeBreaker is a client whose Player has just started a Match with a known code.
func playingCodeBreaker(t *testing.T) *laraveltest.Client {
	client := withAKnownCode(tests.New(t))
	client.Post("/code-breaker", nil).AssertRedirectToRoute("code-breaker")

	return client
}

func sendGuess(client *laraveltest.Client, pegs ...int) *webtest.Response {
	form := url.Values{}
	for _, colour := range pegs {
		form.Add("pegs[]", strconv.Itoa(colour))
	}

	return client.From("/code-breaker").Post("/code-breaker/guesses", form)
}

func TestAGuestStartsACodeBreakerWithoutSeeingTheCode(t *testing.T) {
	client := tests.New(t)

	client.Get("/code-breaker").AssertInertia("CodeBreaker").AssertProp("match", nil)

	client.Post("/code-breaker", nil).AssertRedirectToRoute("code-breaker")

	client.Get("/code-breaker").
		AssertProp("match.board.guesses", []any{}).
		AssertProp("match.board.code", nil).
		AssertProp("match.board.limit", 10).
		AssertProp("match.board.colours", 6).
		AssertProp("match.finished", false)
}

func TestAGuessIsShownWithItsClueAfterARefresh(t *testing.T) {
	client := playingCodeBreaker(t)

	sendGuess(client, 0, 2, 4, 4).AssertRedirect("/code-breaker").AssertValid()

	for range 2 {
		client.Get("/code-breaker").
			AssertProp("match.board.guesses", []map[string]any{{"pegs": []int{0, 2, 4, 4}, "exact": 1, "partial": 1}}).
			AssertProp("match.board.code", nil)
	}
}

func TestAnIncompleteGuessIsRefused(t *testing.T) {
	for name, pegs := range map[string][]int{
		"no pegs":          nil,
		"too few":          {0, 1, 2},
		"too many":         {0, 1, 2, 3, 4},
		"no such colour":   {0, 1, 2, 6},
		"a colour below 0": {0, 1, 2, -1},
	} {
		t.Run(name, func(t *testing.T) {
			client := playingCodeBreaker(t)

			sendGuess(client, pegs...).AssertInvalid("pegs")

			client.Get("/code-breaker").AssertProp("match.board.guesses", []any{})
		})
	}
}

func TestThereIsNothingToGuessBeforeACodeBreakerIsStarted(t *testing.T) {
	sendGuess(tests.New(t), 0, 1, 2, 3).AssertNotFound()
}

func TestASolvedCodeBreakerShowsItsGuessesAndTimeAndIsRecorded(t *testing.T) {
	client := playingCodeBreaker(t)

	sendGuess(client, 5, 5, 5, 5)
	client.Travel(42 * time.Second)
	sendGuess(client, 0, 1, 2, 3).AssertValid()
	client.Travel(time.Minute)

	client.Get("/code-breaker").
		AssertProp("match.finished", true).
		AssertProp("match.seconds", 42).
		AssertProp("match.board.code", []int{0, 1, 2, 3})
	client.AssertDatabaseHas("match_players", db.Values{"score": 2, "outcome": "won"})

	sendGuess(client, 0, 1, 2, 3).AssertInvalidMessage("pegs", "That Match is over.")
}

// missTheCode uses up every guess without finding the code.
func missTheCode(client *laraveltest.Client) {
	for range games.CodeGuesses {
		sendGuess(client, 5, 5, 5, 5).AssertValid()
	}
}

func TestTenWrongGuessesLoseAndRevealTheCode(t *testing.T) {
	client := playingCodeBreaker(t)

	missTheCode(client)

	client.Get("/code-breaker").
		AssertProp("match.finished", true).
		AssertProp("match.board.code", []int{0, 1, 2, 3})
	client.AssertDatabaseHas("match_players", db.Values{"score": 10, "outcome": "lost"})
}

func TestEndingACodeBreakerGoesBackToTheStart(t *testing.T) {
	client := playingCodeBreaker(t)
	sendGuess(client, 5, 5, 5, 5)

	client.Delete("/code-breaker").AssertRedirectToRoute("code-breaker")

	client.Get("/code-breaker").AssertProp("match", nil)
	client.AssertDatabaseHas("matches", db.Values{"status": models.MatchAbandoned})
}

func TestTheHubIsGivenTheResultOfACodeBreaker(t *testing.T) {
	winner := playingCodeBreaker(t)
	sendGuess(winner, 0, 1, 2, 3)
	winner.Travel(time.Second)
	loser := winner.NewBrowser()
	loser.Post("/code-breaker", nil)
	missTheCode(loser)

	assertAnnounced(t, winner.NewBrowser(),
		"A Guest cracked Code Breaker in 1 guess",
		"A Guest didn't crack Code Breaker")
}
