package memory

import (
	"context"
	"sync"
	"time"

	"github.com/divyasree67/contact-import-api/handlers"
	"github.com/divyasree67/contact-import-api/storage"
)

type ContactImportJobStore struct {
	mu   sync.RWMutex
	jobs map[string]storage.ContactImportJob
}

func NewContactImportJobStore() *ContactImportJobStore {
	return &ContactImportJobStore{jobs: map[string]storage.ContactImportJob{}}
}

func (s *ContactImportJobStore) Create(_ context.Context, job storage.ContactImportJob) (storage.ContactImportJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if job.ID == "" {
		job.ID = newID("cij")
	}
	if job.Status == "" {
		job.Status = storage.ContactImportPending
	}
	if job.CreatedAt.IsZero() {
		job.CreatedAt = now
	}
	job.UpdatedAt = now
	s.jobs[job.ID] = job
	return job, nil
}

func (s *ContactImportJobStore) GetByID(_ context.Context, id string) (storage.ContactImportJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, ok := s.jobs[id]
	if !ok {
		return storage.ContactImportJob{}, handlers.ErrNotFound
	}
	return job, nil
}

func (s *ContactImportJobStore) MarkProcessing(_ context.Context, id string) error {
	return s.update(id, func(job *storage.ContactImportJob) {
		job.Status = storage.ContactImportProcessing
	})
}

func (s *ContactImportJobStore) MarkCompleted(_ context.Context, id string, importedRows int, failedRows int) error {
	return s.update(id, func(job *storage.ContactImportJob) {
		job.Status = storage.ContactImportCompleted
		job.ImportedRows = importedRows
		job.FailedRows = failedRows
	})
}

func (s *ContactImportJobStore) MarkFailed(_ context.Context, id string, message string) error {
	return s.update(id, func(job *storage.ContactImportJob) {
		job.Status = storage.ContactImportFailed
		job.ErrorMessage = message
	})
}

func (s *ContactImportJobStore) update(id string, mutate func(*storage.ContactImportJob)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, ok := s.jobs[id]
	if !ok {
		return handlers.ErrNotFound
	}
	mutate(&job)
	job.UpdatedAt = time.Now().UTC()
	s.jobs[id] = job
	return nil
}
