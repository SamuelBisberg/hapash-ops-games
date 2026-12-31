package hub

import (
	"fmt"
	"slices"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/games"
)

// result is a finished Match as the Hub announces it. Anyone at all is sent it, so it
// holds no more than the words of its pop-up.
type result struct {
	// ID is the Match's, by which a browser announces it only once.
	ID int64 `json:"id"`
	// Players are the Nicknames of those the words are about, or none if they are
	// about the Match.
	Players []string `json:"players"`
	Did     string   `json:"did"`
}

func results(r *web.Request) ([]result, error) {
	finished, err := actions.ResultsToAnnounce(r)
	if err != nil {
		return nil, err
	}

	catalog, err := actions.AsNamed(r, services.From(r).Games)
	if err != nil {
		return nil, err
	}

	announced := []result{}
	for _, match := range finished {
		game, _ := catalog.Find(match.GameID)
		announced = append(announced, announce(game, match))
	}

	return announced, nil
}

func announce(game games.Game, match models.Match) result {
	if match.RoomID == nil {
		return announceSinglePlayer(game, match)
	}

	if winners := nicknames(match, games.Won); len(winners) > 0 {
		return result{ID: match.ID, Players: winners, Did: "won " + game.Name}
	}

	// A draw between more than two would be too long to name everyone in.
	if drawn := nicknames(match, games.Draw); len(drawn) == 2 {
		return result{ID: match.ID, Players: drawn, Did: "drew at " + game.Name}
	}

	return result{ID: match.ID, Players: []string{}, Did: game.Name + " ended in a draw"}
}

func announceSinglePlayer(game games.Game, match models.Match) result {
	seated := match.Players[0]
	said := result{ID: match.ID, Players: []string{nickname(seated)}}
	if game.LossVerb != "" && seated.Outcome != nil && *seated.Outcome == games.Lost {
		said.Did = game.LossVerb + " " + game.Name

		return said
	}

	said.Did = game.WinVerb + " " + game.Name
	if game.ScoreUnit != "" && seated.Score != nil {
		unit := game.ScorePlural
		if *seated.Score == 1 {
			unit = game.ScoreUnit
		}
		said.Did += fmt.Sprintf(" in %d %s", *seated.Score, unit)
	}

	return said
}

// nickname is the one they played under. Only a Guest can be without one.
func nickname(seated models.MatchPlayer) string {
	if seated.Nickname == nil {
		return "A Guest"
	}

	return *seated.Nickname
}

func nicknames(match models.Match, outcome games.Outcome) []string {
	seats := slices.SortedFunc(slices.Values(match.Players), func(a, b models.MatchPlayer) int { return a.Seat - b.Seat })

	var named []string
	for _, seated := range seats {
		if seated.Outcome != nil && *seated.Outcome == outcome {
			named = append(named, nickname(seated))
		}
	}

	return named
}
