package application

import (
	"context"
	"time"

	"notifications/internal/domain"
)

// NotificationReader reads a user's notifications in creation order.
type NotificationReader interface {
	// NotificationsAfter returns the user's notifications after position.
	// When there are none, it also returns a channel that is closed as soon
	// as new notifications are saved for that user.
	NotificationsAfter(ctx context.Context, userID string, position int) ([]domain.Notification, <-chan struct{}, error)
}

// GetNotifications returns a user's notifications after a position, waiting
// up to a timeout for new ones when there are none.
type GetNotifications struct {
	store   NotificationReader
	timeout time.Duration
}

func NewGetNotifications(store NotificationReader, timeout time.Duration) *GetNotifications {
	return &GetNotifications{store: store, timeout: timeout}
}
