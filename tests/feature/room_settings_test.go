package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

// changeSettings sends what the Lobby's time limit and penalty controls do.
func changeSettings(player *laraveltest.Client, code string, seconds int, penalty string) *webtest.Response {
	return player.From("/rooms/"+code).Put("/rooms/"+code+"/settings", url.Values{
		"time_limit": {strconv.Itoa(seconds)},
		"penalty":    {penalty},
	})
}

func assertSettings(player *laraveltest.Client, code string, seconds int, penalty string) {
	player.Get("/rooms/"+code).
		AssertProp("room.time_limit", seconds).
		AssertProp("room.penalty", penalty)
}

func TestATicTacToeRoomStartsWithThirtySecondsAndThePenaltyOfLosing(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)

	assertSettings(dana, code, 30, "lose")
	assertSettings(noa, code, 30, "lose")
}

func TestTheRoomIsSentTheTimeLimitsToChooseFrom(t *testing.T) {
	dana, _, code := ticTacToeRoom(t)

	dana.Get("/rooms/"+code).AssertProp("room.time_limits", []int{15, 30, 60})
}

func TestTheHostPicksTheTimeLimitAndThePenaltyAndTheOthersSeeThem(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)

	for _, settings := range []struct {
		seconds int
		penalty string
	}{{15, "none"}, {60, "lose"}, {30, "none"}} {
		changeSettings(dana, code, settings.seconds, settings.penalty).
			AssertRedirect("/rooms/" + code).
			AssertValid()

		assertSettings(noa, code, settings.seconds, settings.penalty)
	}
}

func TestChangingASettingResetsReady(t *testing.T) {
	for name, settings := range map[string]struct {
		seconds int
		penalty string
	}{
		"the time limit": {15, "lose"},
		"the penalty":    {30, "none"},
	} {
		t.Run(name, func(t *testing.T) {
			dana, noa, code := ticTacToeRoom(t)
			setReady(noa, code)

			changeSettings(dana, code, settings.seconds, settings.penalty).AssertValid()

			assertReady(t, dana, code)
		})
	}
}

func TestSavingTheSameSettingsLeavesReadyAlone(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	setReady(noa, code)

	changeSettings(dana, code, 30, "lose").AssertValid()

	assertReady(t, dana, code, "Noa")
}

func TestOnlyTheHostChangesTheSettings(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)

	changeSettings(noa, code, 15, "none").
		AssertInvalidMessage("settings", "Only the Host can change the settings.")
	changeSettings(dana.NewBrowser(), code, 15, "none").
		AssertInvalidMessage("settings", "You aren't in this Room.")

	assertSettings(dana, code, 30, "lose")
}

func TestTheSettingsStayPutWhileAMatchIsPlayed(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	newMatch(t, dana, noa, code)

	changeSettings(dana, code, 15, "none").AssertInvalidMessage("settings", "A Match is being played.")

	assertSettings(dana, code, 30, "lose")
}

func TestATimeLimitOrPenaltyThatIsNotOfferedIsRefused(t *testing.T) {
	dana, _, code := ticTacToeRoom(t)

	changeSettings(dana, code, 45, "lose").AssertInvalid("time_limit")
	changeSettings(dana, code, 30, "forfeit").AssertInvalid("penalty")
	dana.From("/rooms/"+code).Put("/rooms/"+code+"/settings", url.Values{}).
		AssertInvalid("time_limit").
		AssertInvalid("penalty")

	assertSettings(dana, code, 30, "lose")
}
