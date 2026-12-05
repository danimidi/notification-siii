package domain

import (
	"errors"
	"reflect"
	"slices"
)

// ErrEventConflict means an event with the same ID exists with different content.
var ErrEventConflict = errors.New("event already exists with different content")

// Event is something that happened and must be notified to a set of users.
type Event struct {
	ID      string
	UserIDs []string
	Type    string
	Payload map[string]any
}

// Notifications returns one notification per recipient of the event.
func (e Event) Notifications() []Notification {
	notifications := make([]Notification, 0, len(e.UserIDs))
	for _, userID := range e.UserIDs {
		notifications = append(notifications, Notification{
			EventID: e.ID,
			UserID:  userID,
			Type:    e.Type,
			Payload: e.Payload,
		})
	}
	return notifications
}

// SameContent reports whether both events have the same type, payload and
// recipients, regardless of recipient order.
func (e Event) SameContent(other Event) bool {
	return e.Type == other.Type &&
		reflect.DeepEqual(e.Payload, other.Payload) &&
		slices.Equal(slices.Sorted(slices.Values(e.UserIDs)), slices.Sorted(slices.Values(other.UserIDs)))
}
