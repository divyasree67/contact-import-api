package storage

import (
	"context"
	"time"
)

type Contact struct {
	ID        string
	UserID    string
	Name      string
	Email     string
	Phone     string
	Address1  string
	Address2  string
	City      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ContactImportStatus string

const (
	ContactImportPending    ContactImportStatus = "pending"
	ContactImportProcessing ContactImportStatus = "processing"
	ContactImportCompleted  ContactImportStatus = "completed"
	ContactImportFailed     ContactImportStatus = "failed"
)

type ContactImportJob struct {
	ID           string
	UserID       string
	Status       ContactImportStatus
	TotalRows    int
	ImportedRows int
	FailedRows   int
	ErrorMessage string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ContactImportMessage struct {
	JobID    string
	UserID   string
	Contacts []Contact
}

type ContactImportConsumer interface {
	Run(ctx context.Context) error
}

type ContactStore interface {
	Create(ctx context.Context, contact Contact) (Contact, error)
	BulkCreate(ctx context.Context, contacts []Contact) (int, int, error)
	GetByID(ctx context.Context, id string) (Contact, error)
	List(ctx context.Context, userID string) ([]Contact, error)
}

type ContactImportJobStore interface {
	Create(ctx context.Context, job ContactImportJob) (ContactImportJob, error)
	GetByID(ctx context.Context, id string) (ContactImportJob, error)
	MarkProcessing(ctx context.Context, id string) error
	MarkCompleted(ctx context.Context, id string, importedRows int, failedRows int) error
	MarkFailed(ctx context.Context, id string, message string) error
}

type ContactImportPublisher interface {
	PublishContactImport(ctx context.Context, message ContactImportMessage) error
}
