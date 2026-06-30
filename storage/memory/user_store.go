package memory

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"sync"

	"github.com/divyasree67/contact-import-api/handlers"
	"github.com/divyasree67/contact-import-api/storage"
)

type UserStore struct {
	mu      sync.RWMutex
	users   map[string]storage.User
	byPhone map[string]string
}

func NewUserStore() *UserStore {
	return &UserStore{
		users:   map[string]storage.User{},
		byPhone: map[string]string{},
	}
}

func (s *UserStore) Create(_ context.Context, user storage.User) (storage.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.byPhone[user.Phone]; ok {
		return storage.User{}, handlers.ErrAlreadyExists
	}
	if user.ID == "" {
		user.ID = newID("usr")
	}
	s.users[user.ID] = user
	s.byPhone[user.Phone] = user.ID
	return user, nil
}

func (s *UserStore) GetByID(_ context.Context, id string) (storage.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return storage.User{}, handlers.ErrNotFound
	}
	return user, nil
}

func (s *UserStore) GetByPhone(_ context.Context, phone string) (storage.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.byPhone[phone]
	if !ok {
		return storage.User{}, handlers.ErrNotFound
	}
	return s.users[id], nil
}

func (s *UserStore) List(_ context.Context) ([]storage.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]storage.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	sort.Slice(users, func(i, j int) bool {
		return users[i].CreatedAt.After(users[j].CreatedAt)
	})
	return users, nil
}

func newID(prefix string) string {
	var bytes [8]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return prefix + "_fallback"
	}
	return prefix + "_" + hex.EncodeToString(bytes[:])
}
