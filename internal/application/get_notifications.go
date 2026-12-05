package application

import (
	"context"
	"errors"
	"time"

	"notifications/internal/domain"
)

// ErrPositionOutOfRange means the position is beyond the user's notifications.
var ErrPositionOutOfRange = errors.New("position beyond the user's notifications")

// NotificationReader reads a user's notifications in creation order.
type NotificationReader interface {
	// NotificationsAfter returns the user's notifications after position.
	// When there are none, it also returns a channel that is closed as soon
	// as new notifications are saved for that user. It returns
	// ErrPositionOutOfRange when position is greater than the number of
	// notifications the user has.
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

type GetNotificationsResult struct {
	Notifications []domain.Notification
	// NextPosition is where the next read should start.
	NextPosition int
}

func (uc *GetNotifications) Execute(ctx context.Context, userID string, position int) (GetNotificationsResult, error) {
	timer := time.NewTimer(uc.timeout)
	defer timer.Stop()

	for {
		notifications, changed, err := uc.store.NotificationsAfter(ctx, userID, position)
		if err != nil {
			return GetNotificationsResult{}, err
		}
		if len(notifications) > 0 {
			return GetNotificationsResult{
				Notifications: notifications,
				NextPosition:  position + len(notifications),
			}, nil
		}

		select {
		case <-changed:
		case <-timer.C:
			return GetNotificationsResult{NextPosition: position}, nil
		case <-ctx.Done():
			return GetNotificationsResult{}, ctx.Err()
		}
	}
}
