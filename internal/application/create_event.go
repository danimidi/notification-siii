package application

import (
	"context"

	"notifications/internal/domain"
)

// NotificationStore persists notifications.
type NotificationStore interface {
	Save(ctx context.Context, notifications []domain.Notification) error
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
}

// CreateEvent creates one notification per recipient of an event.
type CreateEvent struct {
	store NotificationStore
}

func NewCreateEvent(store NotificationStore) *CreateEvent {
	return &CreateEvent{store: store}
}

func (uc *CreateEvent) Execute(ctx context.Context, cmd CreateEventCommand) (CreateEventResult, error) {
	notifications := make([]domain.Notification, 0, len(cmd.UserIDs))
	seen := make(map[string]bool, len(cmd.UserIDs))
	for _, userID := range cmd.UserIDs {
		if seen[userID] {
			continue
		}
		seen[userID] = true
		notifications = append(notifications, domain.Notification{
			EventID: cmd.EventID,
			UserID:  userID,
			Type:    cmd.Type,
			Payload: cmd.Payload,
		})
	}

	if err := uc.store.Save(ctx, notifications); err != nil {
		return CreateEventResult{}, err
	}
	return CreateEventResult{EventID: cmd.EventID, NotificationsCreated: len(notifications)}, nil
}
