package factories

import (
	"crypto/rand"
	"encoding/json/jsontext"
	"encoding/json/v2"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
	"app/support/games"
)

// Match is a Memory Match being played, whose Player the test has to seat.
var Match = factory.New(func(fake *factory.Faker) models.Match {
	// A new state always encodes.
	state, _ := json.Marshal(games.MemoryMatchRules{}.Begin([]int{0}))

	return models.Match{
		GameID:    games.MemoryMatch,
		State:     db.NewJSON[jsontext.Value](state),
		Status:    models.MatchPlaying,
		StartedAt: fake.Now(),
	}
})

// MatchPlayer is a Guest at a Match, which the test has to name with MatchID.
var MatchPlayer = factory.New(func(*factory.Faker) models.MatchPlayer {
	return models.MatchPlayer{GuestKey: new(rand.Text()), Nickname: new(rand.Text()[:20])}
})
