package memory

import (
	"context"
	"slices"
	"sync"

	"notifications/internal/domain"
)

// Store keeps events and notifications in memory. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	events map[string]domain.Event
	byUser map[string][]domain.Notification
}

func NewStore() *Store {
	return &Store{
		events: make(map[string]domain.Event),
		byUser: make(map[string][]domain.Notification),
	}
}

func (s *Store) SaveEvent(ctx context.Context, event domain.Event, notifications []domain.Notification) (domain.Event, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if stored, ok := s.events[event.ID]; ok {
		return stored, false, nil
	}

	s.events[event.ID] = event
	for _, n := range notifications {
		s.byUser[n.UserID] = append(s.byUser[n.UserID], n)
	}
	return event, true, nil
}

func (s *Store) NotificationsAfter(ctx context.Context, userID string, position int) ([]domain.Notification, <-chan struct{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.byUser[userID][position:]), nil, nil
}

// NotificationsFor returns a copy of the user's notifications in creation order.
func (s *Store) NotificationsFor(userID string) []domain.Notification {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.byUser[userID])
}
