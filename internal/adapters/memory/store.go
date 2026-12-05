package memory

import (
	"context"
	"slices"
	"sync"

	"notifications/internal/domain"
)

// Store keeps notifications in memory. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	byUser map[string][]domain.Notification
}

func NewStore() *Store {
	return &Store{byUser: make(map[string][]domain.Notification)}
}

func (s *Store) Save(ctx context.Context, notifications []domain.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, n := range notifications {
		s.byUser[n.UserID] = append(s.byUser[n.UserID], n)
	}
	return nil
}

// NotificationsFor returns a copy of the user's notifications in creation order.
func (s *Store) NotificationsFor(userID string) []domain.Notification {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.byUser[userID])
}
