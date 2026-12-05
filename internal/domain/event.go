package domain

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
)

// ErrInvalidEvent means the event data breaks a validation rule.
var ErrInvalidEvent = errors.New("invalid event")

// ErrEventConflict means an event with the same ID exists with different content.
var ErrEventConflict = errors.New("event already exists with different content")

// Event is something that happened and must be notified to a set of users.
type Event struct {
	ID      string
	UserIDs []string
	Type    string
	Payload map[string]any
}

// NewEvent validates the event data and removes duplicated recipients,
// keeping the order of first appearance.
func NewEvent(id string, userIDs []string, eventType string, payload map[string]any) (Event, error) {
	if id == "" {
		return Event{}, fmt.Errorf("%w: event_id is required", ErrInvalidEvent)
	}
	if eventType == "" {
		return Event{}, fmt.Errorf("%w: type is required", ErrInvalidEvent)
	}
	if payload == nil {
		return Event{}, fmt.Errorf("%w: payload must be a JSON object", ErrInvalidEvent)
	}
	if len(userIDs) == 0 {
		return Event{}, fmt.Errorf("%w: user_ids must not be empty", ErrInvalidEvent)
	}

	unique := make([]string, 0, len(userIDs))
	seen := make(map[string]bool, len(userIDs))
	for _, userID := range userIDs {
		if userID == "" {
			return Event{}, fmt.Errorf("%w: user_ids must not contain empty values", ErrInvalidEvent)
		}
		if seen[userID] {
			continue
		}
		seen[userID] = true
		unique = append(unique, userID)
	}

	return Event{ID: id, UserIDs: unique, Type: eventType, Payload: payload}, nil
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
