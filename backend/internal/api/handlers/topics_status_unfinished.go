package handlers

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// completionLookup tells which deliveries would have a recorded completion if
// their download had finished. One per request: it remembers each client.
type completionLookup struct {
	h       *Topics
	uid     uuid.UUID
	tracked map[uuid.UUID]bool
}

// unfinished reports a delivery whose download is known not to have been seen
// to finish. It asks the client the delivery went to, which is not always the
// topic's present one. Where nobody records completions (the watcher is off,
// the client has no live status or is gone) nothing is known, so it is false.
func (l *completionLookup) unfinished(ctx context.Context, d *domain.TopicDelivery) bool {
	if d.Completed || !l.h.CompletionsRecorded || d.ClientID == nil || l.h.Clients == nil {
		return false
	}
	tracked, ok := l.tracked[*d.ClientID]
	if !ok {
		tracked = l.isTracked(ctx, *d.ClientID)
		l.tracked[*d.ClientID] = tracked
	}
	return tracked
}

func (l *completionLookup) isTracked(ctx context.Context, clientID uuid.UUID) bool {
	client, err := l.h.Clients.GetByID(ctx, clientID, l.uid)
	if err != nil {
		// Not readable now, but it exists: do not claim a finished download.
		return !errors.Is(err, repo.ErrNotFound)
	}
	if client == nil {
		return false
	}
	_, ok := registry.GetClient(client.ClientName).(registry.WithStatus)
	return ok
}
