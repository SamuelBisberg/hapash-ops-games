package actions

import (
	"context"
	"fmt"

	"go.laravel.com/event"

	"app/events"
	"app/services"
)

// roomChanged has the screens of a Room, and the Hub, fetch their views again.
func roomChanged(ctx context.Context, id int64) error {
	return announce(ctx, events.Updated{Room: id, Hub: true})
}

// lobbyChanged is for a change to a Room that the Hub shows nothing of.
func lobbyChanged(ctx context.Context, id int64) error {
	return announce(ctx, events.Updated{Room: id})
}

// hubChanged is for a change that only the Hub shows.
func hubChanged(ctx context.Context) error {
	return announce(ctx, events.Updated{Hub: true})
}

// announce broadcasts an update, if sockets are on. Call it inside the transaction that
// makes the change: it is then sent once that commits, and a failure to send it is
// reported and fails nothing.
func announce(ctx context.Context, update events.Updated) error {
	if !services.From(ctx).Sockets {
		return nil
	}
	if err := event.Dispatch(ctx, update); err != nil {
		return fmt.Errorf("announcing an update: %w", err)
	}

	return nil
}
