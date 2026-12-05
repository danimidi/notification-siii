package application

import (
	"context"

	"notifications/internal/domain"
)

// EventStore persists events and their notifications.
type EventStore interface {
	// SaveEvent atomically stores the event and its notifications unless an
	// event with the same ID already exists. It returns the stored event and
	// whether this call created it.
	SaveEvent(ctx context.Context, event domain.Event, notifications []domain.Notification) (domain.Event, bool, error)
}

type CreateEventCommand struct {
	EventID string
	UserIDs []string
	Type    string
	Payload map[string]any
}

type CreateEventResult struct {
	EventID              string
	NotificationsCreated int
	// Created is false when the event had already been processed.
	Created bool
}

// CreateEvent creates one notification per recipient of an event.
type CreateEvent struct {
	store EventStore
}

func NewCreateEvent(store EventStore) *CreateEvent {
	return &CreateEvent{store: store}
}

func (uc *CreateEvent) Execute(ctx context.Context, cmd CreateEventCommand) (CreateEventResult, error) {
	event, err := domain.NewEvent(cmd.EventID, cmd.UserIDs, cmd.Type, cmd.Payload)
	if err != nil {
		return CreateEventResult{}, err
	}

	stored, created, err := uc.store.SaveEvent(ctx, event, event.Notifications())
	if err != nil {
		return CreateEventResult{}, err
	}
	if !created && !stored.SameContent(event) {
		return CreateEventResult{}, domain.ErrEventConflict
	}
	return CreateEventResult{
		EventID:              stored.ID,
		NotificationsCreated: len(stored.UserIDs),
		Created:              created,
	}, nil
}
