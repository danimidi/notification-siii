package memory

import (
	"context"

	"notifications/internal/domain"
)

// Store keeps notifications in memory.
type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) Save(ctx context.Context, notifications []domain.Notification) error {
	return nil
}

func (s *Store) NotificationsFor(userID string) []domain.Notification {
	return nil
}
