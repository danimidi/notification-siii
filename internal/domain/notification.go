package domain

// Notification is a message delivered to a single user as a result of an event.
type Notification struct {
	EventID string
	UserID  string
	Type    string
	Payload map[string]any
}
