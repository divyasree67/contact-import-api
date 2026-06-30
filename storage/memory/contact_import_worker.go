package memory

import (
	"context"

	"github.com/divyasree67/contact-import-api/storage"
)

type ContactImportWorker struct {
	contacts storage.ContactStore
	jobs     storage.ContactImportJobStore
	queue    chan storage.ContactImportMessage
}

func NewContactImportWorker(contacts storage.ContactStore, jobs storage.ContactImportJobStore) *ContactImportWorker {
	worker := &ContactImportWorker{
		contacts: contacts,
		jobs:     jobs,
		queue:    make(chan storage.ContactImportMessage, 100),
	}
	go worker.run()
	return worker
}

func (w *ContactImportWorker) PublishContactImport(ctx context.Context, message storage.ContactImportMessage) error {
	select {
	case w.queue <- message:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *ContactImportWorker) run() {
	for message := range w.queue {
		ctx := context.Background()
		if err := w.jobs.MarkProcessing(ctx, message.JobID); err != nil {
			continue
		}
		imported, failed, err := w.contacts.BulkCreate(ctx, message.Contacts)
		if err != nil {
			_ = w.jobs.MarkFailed(ctx, message.JobID, err.Error())
			continue
		}
		_ = w.jobs.MarkCompleted(ctx, message.JobID, imported, failed)
	}
}
