package memory

import (
	"context"
	"slices"
	"sync"

	"notifications/internal/application"
	"notifications/internal/domain"
)

// Store keeps events and notifications in memory. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	events map[string]domain.Event
	byUser map[string][]domain.Notification
	// waiters holds, per user, a channel closed on that user's next notification.
	waiters map[string]chan struct{}
}

func NewStore() *Store {
	return &Store{
		events:  make(map[string]domain.Event),
		byUser:  make(map[string][]domain.Notification),
		waiters: make(map[string]chan struct{}),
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
		if ch, ok := s.waiters[n.UserID]; ok {
			close(ch)
			delete(s.waiters, n.UserID)
		}
	}
	return event, true, nil
}

func (s *Store) NotificationsAfter(ctx context.Context, userID string, position int) ([]domain.Notification, <-chan struct{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	all := s.byUser[userID]
	if position > len(all) {
		return nil, nil, application.ErrPositionOutOfRange
	}
	if position < len(all) {
		return slices.Clone(all[position:]), nil, nil
	}

	ch, ok := s.waiters[userID]
	if !ok {
		ch = make(chan struct{})
		s.waiters[userID] = ch
	}
	return nil, ch, nil
}

// NotificationsFor returns a copy of the user's notifications in creation order.
func (s *Store) NotificationsFor(userID string) []domain.Notification {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.byUser[userID])
}
