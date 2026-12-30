package factories

import (
	"crypto/rand"

	"go.laravel.com/factory"

	"app/models"
	"app/support/games"
)

var Room = factory.New(func(fake *factory.Faker) models.Room {
	return models.Room{
		Code:           rand.Text()[:5],
		GameID:         games.TicTacToe,
		TimeLimit:      games.DefaultTimeLimit,
		Penalty:        games.LosePenalty,
		LastActivityAt: fake.Now(),
	}
})

// RoomPlayer is a Guest in a Room, which the test has to name with RoomID.
var RoomPlayer = factory.New(func(fake *factory.Faker) models.RoomPlayer {
	return models.RoomPlayer{
		GuestKey:   new(rand.Text()),
		Nickname:   rand.Text()[:20],
		Status:     models.RoomMember,
		JoinedAt:   fake.Now(),
		LastSeenAt: fake.Now(),
	}
})
