package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/divyasree67/contact-import-api/handlers"
	"github.com/divyasree67/contact-import-api/storage"
)

type ContactStore struct {
	mu       sync.RWMutex
	contacts map[string]storage.Contact
}

func NewContactStore() *ContactStore {
	return &ContactStore{contacts: map[string]storage.Contact{}}
}

func (s *ContactStore) Create(_ context.Context, contact storage.Contact) (storage.Contact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if contact.ID == "" {
		contact.ID = newID("cnt")
	}
	if contact.CreatedAt.IsZero() {
		contact.CreatedAt = now
	}
	contact.UpdatedAt = now

	s.contacts[contact.ID] = contact
	return contact, nil
}

func (s *ContactStore) BulkCreate(ctx context.Context, contacts []storage.Contact) (int, int, error) {
	imported := 0
	failed := 0
	for _, contact := range contacts {
		if contact.Name == "" {
			failed++
			continue
		}
		if _, err := s.Create(ctx, contact); err != nil {
			failed++
			continue
		}
		imported++
	}
	return imported, failed, nil
}

func (s *ContactStore) GetByID(_ context.Context, id string) (storage.Contact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	contact, ok := s.contacts[id]
	if !ok {
		return storage.Contact{}, handlers.ErrNotFound
	}
	return contact, nil
}

func (s *ContactStore) List(_ context.Context, userID string) ([]storage.Contact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	contacts := make([]storage.Contact, 0, len(s.contacts))
	for _, contact := range s.contacts {
		if userID == "" || contact.UserID == userID {
			contacts = append(contacts, contact)
		}
	}
	sort.Slice(contacts, func(i, j int) bool {
		return contacts[i].Name < contacts[j].Name
	})
	return contacts, nil
}
