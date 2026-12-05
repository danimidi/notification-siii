package application

import (
	"context"

	"notifications/internal/domain"
)

// NotificationStore persists notifications.
type NotificationStore interface {
	Save(ctx context.Context, notifications []domain.Notification) error
}

// CreateEvent creates one notification per recipient of an event.
type CreateEvent struct {
	store NotificationStore
}

func NewCreateEvent(store NotificationStore) *CreateEvent {
	return &CreateEvent{store: store}
}
