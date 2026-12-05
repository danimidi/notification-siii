package domain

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
