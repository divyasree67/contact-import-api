package resources

import (
	"sync"
	"time"

	"github.com/divyasree67/contact-import-api/storage"
	memorystore "github.com/divyasree67/contact-import-api/storage/memory"
)

var (
	contactOnce        sync.Once
	contactDataStorage storage.ContactStore

	contactImportJobOnce        sync.Once
	contactImportJobDataStorage storage.ContactImportJobStore

	contactImportPublisherOnce sync.Once
	contactImportPublisher     storage.ContactImportPublisher
)

type Contact struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address1  string    `json:"address1"`
	Address2  string    `json:"address2"`
	City      string    `json:"city"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ContactImportJob struct {
	ID           string                      `json:"id"`
	UserID       string                      `json:"user_id"`
	Status       storage.ContactImportStatus `json:"status"`
	TotalRows    int                         `json:"total_rows"`
	ImportedRows int                         `json:"imported_rows"`
	FailedRows   int                         `json:"failed_rows"`
	ErrorMessage string                      `json:"error_message"`
	CreatedAt    time.Time                   `json:"created_at"`
	UpdatedAt    time.Time                   `json:"updated_at"`
}

func NewContact(contact storage.Contact) Contact {
	return Contact{
		ID:        contact.ID,
		UserID:    contact.UserID,
		Name:      contact.Name,
		Email:     contact.Email,
		Phone:     contact.Phone,
		Address1:  contact.Address1,
		Address2:  contact.Address2,
		City:      contact.City,
		CreatedAt: contact.CreatedAt,
		UpdatedAt: contact.UpdatedAt,
	}
}

func NewContactImportJob(job storage.ContactImportJob) ContactImportJob {
	return ContactImportJob{
		ID:           job.ID,
		UserID:       job.UserID,
		Status:       job.Status,
		TotalRows:    job.TotalRows,
		ImportedRows: job.ImportedRows,
		FailedRows:   job.FailedRows,
		ErrorMessage: job.ErrorMessage,
		CreatedAt:    job.CreatedAt,
		UpdatedAt:    job.UpdatedAt,
	}
}

func GetContactDataStorage() storage.ContactStore {
	contactOnce.Do(func() {
		contactDataStorage = memorystore.NewContactStore()
	})
	return contactDataStorage
}

func GetContactImportJobDataStorage() storage.ContactImportJobStore {
	contactImportJobOnce.Do(func() {
		contactImportJobDataStorage = memorystore.NewContactImportJobStore()
	})
	return contactImportJobDataStorage
}

func GetContactImportPublisher() storage.ContactImportPublisher {
	contactImportPublisherOnce.Do(func() {
		contactImportPublisher = memorystore.NewContactImportWorker(
			GetContactDataStorage(),
			GetContactImportJobDataStorage(),
		)
	})
	return contactImportPublisher
}
