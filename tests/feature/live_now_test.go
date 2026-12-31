package feature_test

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/support/games"
	"app/tests"
)

// liveRoom is a Room where Dana, its Host, and Noa are playing a Match, and Gil is on
// the Hub. The clock stands still, so that Players stay in the order they came.
func liveRoom(t *testing.T) (dana, noa, gil *laraveltest.Client, code string) {
	t.Helper()

	dana = tests.New(t)
	dana.Freeze()
	code = createRoom(t, dana, "Dana")
	noa = dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	newMatch(t, dana, noa, code)

	return dana, noa, dana.NewBrowser(), code
}

type liveEntry struct {
	Room     int64  `json:"room"`
	Game     string `json:"game"`
	Progress string `json:"progress"`
	Full     bool   `json:"full"`
	Yours    string `json:"yours"`
	Players  []struct {
		Nickname string `json:"nickname"`
		Score    *int   `json:"score"`
		Leads    bool   `json:"leads"`
	} `json:"players"`
}

func liveNow(player *laraveltest.Client) []liveEntry {
	return player.Get("/").Prop[[]liveEntry]("live")
}

// scores is each Player of a listed Match with their score, in the order of their names.
func (e liveEntry) scores() []string {
	var scores []string
	for _, player := range e.Players {
		entry := player.Nickname
		if player.Score != nil {
			entry += fmt.Sprintf(" %d", *player.Score)
		}
		scores = append(scores, entry)
	}
	slices.Sort(scores)

	return scores
}

// onlyLive is the one Match that is listed.
func onlyLive(t *testing.T, player *laraveltest.Client) liveEntry {
	t.Helper()

	listed := liveNow(player)
	if len(listed) != 1 {
		t.Fatalf("want one Match listed, got %+v", listed)
	}

	return listed[0]
}

func assertNothingLive(t *testing.T, player *laraveltest.Client) {
	t.Helper()

	if listed := liveNow(player); listed == nil || len(listed) != 0 {
		t.Errorf("want an empty list, got %+v", listed)
	}
}

func assertScores(t *testing.T, player *laraveltest.Client, want ...string) {
	t.Helper()

	if got := onlyLive(t, player).scores(); !slices.Equal(got, want) {
		t.Errorf("want the scores %q, got %q", want, got)
	}
}

// winAndRematch plays the running Match out, which the one who started wins, and
// starts the next one, which the other starts. It returns the winner's Nickname.
func winAndRematch(t *testing.T, dana, noa *laraveltest.Client, code string) string {
	t.Helper()

	var winner string
	for _, seated := range matchIn(dana, code).Players {
		if seated.Seat == 0 {
			winner = seated.Nickname
		}
	}
	playOut(t, dana, noa, code)
	newMatch(t, dana, noa, code)

	return winner
}

func TestTheHubListsARunningMatch(t *testing.T) {
	dana, _, gil, code := liveRoom(t)

	listed := onlyLive(t, gil)
	if listed.Room != roomWithCode(t, dana, code).ID || listed.Game != "Tic-Tac-Toe" ||
		listed.Progress != "0 of 9 squares taken" || listed.Full || listed.Yours != "" {
		t.Errorf("unexpected entry %+v", listed)
	}
	assertScores(t, gil, "Dana 0", "Noa 0")
}

// What a list holds is what anyone at all may see of a Room.
func TestTheListCarriesNoRoomCodeAndNothingSecret(t *testing.T) {
	_, _, gil, code := liveRoom(t)

	page := gil.Get("/")

	page.AssertDontSee(code)
	listed := page.Prop[[]map[string]any]("live")
	assertKeys(t, listed[0], "full", "game", "players", "progress", "room", "yours")
	for _, player := range listed[0]["players"].([]any) {
		assertKeys(t, player.(map[string]any), "leads", "nickname", "score")
	}
}

func assertKeys(t *testing.T, got map[string]any, want ...string) {
	t.Helper()

	if keys := slices.Sorted(maps.Keys(got)); !slices.Equal(keys, want) {
		t.Errorf("want only %q, got %q", want, keys)
	}
}

func TestTheHubFetchesTheListOnItsOwn(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	page := gil.Get("/")

	// Whoever's Turn it is takes the middle square.
	mover := noa
	for _, seated := range matchIn(dana, code).Players {
		if seated.You && seated.Seat == 0 {
			mover = dana
		}
	}
	take(mover, code, 4).AssertValid()

	listed := page.ReloadOnly("live").Prop[[]liveEntry]("live")
	if len(listed) != 1 || listed[0].Progress != "1 of 9 squares taken" {
		t.Errorf("want the poll to show the Match moving on, got %+v", listed)
	}
}

func TestOnlyRunningRoomMatchesAreListed(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")
	client.NewBrowser().Post("/memory-match", nil).AssertValid()

	// A Lobby, and a Single-player Match...
	assertNothingLive(t, client)

	newMatch(t, client, noa, code)
	playOut(t, client, noa, code)

	assertNothingLive(t, client)
}

func TestAPlayerSeesWhichListedRoomIsTheirs(t *testing.T) {
	dana, noa, _, _ := liveRoom(t)

	for _, player := range []*laraveltest.Client{dana, noa} {
		if got := onlyLive(t, player).Yours; got != "member" {
			t.Errorf("want the Room marked as theirs, got %q", got)
		}
	}
}

func TestTheScoreIsEachPlayersWinsInThatRoom(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)

	first := winAndRematch(t, dana, noa, code)

	want := map[string][]string{"Dana": {"Dana 1", "Noa 0"}, "Noa": {"Dana 0", "Noa 1"}}[first]
	assertScores(t, gil, want...)

	// The other starts the rematch, so it is their win this time.
	winAndRematch(t, dana, noa, code)

	assertScores(t, gil, "Dana 1", "Noa 1")
}

func TestWinsInAnotherRoomDontCount(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	winAndRematch(t, dana, noa, code)
	leave(t, dana, code, "Dana")
	leave(t, noa, code, "Noa")

	other := createRoom(t, dana, "Dana")
	joinRoom(noa, other, "Noa")
	newMatch(t, dana, noa, other)

	listed := liveNow(gil)
	i := slices.IndexFunc(listed, func(e liveEntry) bool { return e.Room == roomWithCode(t, dana, other).ID })
	if i < 0 || !slices.Equal(listed[i].scores(), []string{"Dana 0", "Noa 0"}) {
		t.Errorf("want the new Room's score to start at nothing, got %+v", listed)
	}
}

func TestAMatchInARoomThatHasSatIdleForAnHourIsNotListed(t *testing.T) {
	_, _, gil, _ := liveRoom(t)

	gil.Travel(time.Hour)

	assertNothingLive(t, gil)
}

// scoringRules are a made-up Game that keeps a score of its own, in which the second
// seat leads.
type scoringRules struct{ openRules }

type scoringState struct{ openState }

func (scoringRules) Begin([]int) games.State { return &scoringState{} }

func (scoringRules) Load(stored []byte) (games.State, error) {
	var state scoringState

	return &state, json.Unmarshal(stored, &state)
}

func (*scoringState) Summary() games.Summary {
	return games.Summary{Progress: "Round 2 of 5", Leaders: []int{1}, Points: 3}
}

func TestAGameWithItsOwnScoreShowsItsProgressAndLeader(t *testing.T) {
	dana := tests.New(t)
	dana.Freeze()
	catalog := slices.Clone(games.All)
	for i := range catalog {
		if catalog[i].ID == games.LowestUniqueNumber {
			catalog[i].Rules = scoringRules{}
		}
	}
	services.From(dana.Context()).Games = catalog
	code := dana.Post("/rooms", url.Values{"game": {"lowest-unique-number"}, "nickname": {"Dana"}}).
		Prop[string]("room.code")
	noa, gil := dana.NewBrowser(), dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	joinRoom(gil, code, "Gil").AssertValid()
	setReady(noa, code).AssertValid()
	setReady(gil, code).AssertValid()
	start(dana, code).AssertValid()

	listed := onlyLive(t, dana.NewBrowser())

	if listed.Progress != "Round 2 of 5" {
		t.Errorf("want the Round, got %q", listed.Progress)
	}
	if got := listed.scores(); !slices.Equal(got, []string{"Dana", "Gil", "Noa 3"}) {
		t.Errorf("want only the leader's points, got %q", got)
	}
	for _, player := range listed.Players {
		if player.Leads != (player.Nickname == "Noa") {
			t.Errorf("want only Noa marked as leading, got %+v", listed.Players)
		}
	}
}

// Nothing runs on a timer, so it is the list that finds these out.
func TestAMatchThatIsOverByNowIsNotListed(t *testing.T) {
	for name, pass := range map[string]func(dana, noa, gil *laraveltest.Client, code string){
		"its Turn ran out": func(dana, noa, gil *laraveltest.Client, code string) {
			gil.Travel(30 * time.Second)
		},
		"everyone went silent": func(dana, noa, gil *laraveltest.Client, code string) {
			gil.Travel(3 * time.Minute)
		},
	} {
		t.Run(name, func(t *testing.T) {
			dana, noa, gil, code := liveRoom(t)
			path := liveRequestPath(t, dana, code)

			pass(dana, noa, gil, code)

			assertNothingLive(t, gil)
			assertNotAsked(askToJoin(gil, path, "Gil"), gil, noMatchToAsk)
		})
	}
}

// setListed sends what the Host's switch in the Lobby does.
func setListed(player *laraveltest.Client, code string, listed bool) *webtest.Response {
	from := player.From("/rooms/" + code)
	if listed {
		return from.Post("/rooms/"+code+"/listing", nil)
	}

	return from.Delete("/rooms/" + code + "/listing")
}

func TestARoomIsListedUnlessItsHostHidesIt(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	noa.Get("/rooms/"+code).AssertProp("room.listed", true)

	setListed(dana, code, false).AssertRedirect("/rooms/" + code).AssertValid()

	assertNothingLive(t, gil)
	noa.Get("/rooms/"+code).AssertProp("room.listed", false)

	setListed(dana, code, true).AssertValid()

	onlyLive(t, gil)
}

func TestOnlyTheHostHidesTheRoom(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)

	setListed(noa, code, false).
		AssertRedirect("/rooms/"+code).
		AssertInvalidMessage("listing", "Only the Host can hide or show the Room.")
	setListed(gil, code, false).AssertInvalid("listing")

	dana.Get("/rooms/"+code).AssertProp("room.listed", true)
	onlyLive(t, gil)
}

func TestAnAccountsRoomIsListedUnderItsNickname(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })
	dana := client.ActingAs(&user)
	code := createRoom(t, dana, "")
	noa := client.NewBrowser()
	noa.Post("/rooms/"+code+"/players", url.Values{"nickname": {"Noa"}})
	newMatch(t, dana, noa, code)

	assertScores(t, client.NewBrowser(), "Dana 0", "Noa 0")
}
