package memory

import (
	"context"
	"sync"

	"github.com/divyasree67/contact-import-api/storage"
)

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]storage.Session
}

func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: map[string]storage.Session{}}
}

func (s *SessionStore) Create(_ context.Context, session storage.Session) (storage.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[session.Token] = session
	return session, nil
}
