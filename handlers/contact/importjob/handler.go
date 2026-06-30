package importjob

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/divyasree67/contact-import-api/handlers"
	"github.com/divyasree67/contact-import-api/resources"
	"github.com/divyasree67/contact-import-api/storage"
)

type Action string

const (
	ActionSubmit Action = "submit"
	ActionStatus Action = "status"
)

type ContactRow struct {
	Name     string
	Email    string
	Phone    string
	Address1 string
	Address2 string
	City     string
}

type Request struct {
	Action   Action
	JobID    string
	UserID   string
	Contacts []ContactRow
}

type Response struct {
	Job resources.ContactImportJob
}

type Handler struct {
	jobs      storage.ContactImportJobStore
	publisher storage.ContactImportPublisher
}

func NewHandler(jobs storage.ContactImportJobStore, publisher storage.ContactImportPublisher) *Handler {
	return &Handler{jobs: jobs, publisher: publisher}
}

func (h Handler) Handle(ctx context.Context, req Request) (Response, error) {
	switch req.Action {
	case ActionStatus:
		return h.status(ctx, req)
	case "", ActionSubmit:
		return h.submit(ctx, req)
	default:
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "invalid import action"}
	}
}

func (h Handler) submit(ctx context.Context, req Request) (Response, error) {
	if len(req.Contacts) == 0 {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "contacts are required"}
	}

	now := time.Now().UTC()
	job, err := h.jobs.Create(ctx, storage.ContactImportJob{
		UserID:    strings.TrimSpace(req.UserID),
		Status:    storage.ContactImportPending,
		TotalRows: len(req.Contacts),
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return Response{}, err
	}

	contacts := make([]storage.Contact, 0, len(req.Contacts))
	for _, row := range req.Contacts {
		contacts = append(contacts, storage.Contact{
			UserID:    strings.TrimSpace(req.UserID),
			Name:      strings.TrimSpace(row.Name),
			Email:     strings.TrimSpace(row.Email),
			Phone:     strings.TrimSpace(row.Phone),
			Address1:  strings.TrimSpace(row.Address1),
			Address2:  strings.TrimSpace(row.Address2),
			City:      strings.TrimSpace(row.City),
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	if err := h.publisher.PublishContactImport(ctx, storage.ContactImportMessage{
		JobID:    job.ID,
		UserID:   job.UserID,
		Contacts: contacts,
	}); err != nil {
		_ = h.jobs.MarkFailed(ctx, job.ID, err.Error())
		return Response{}, err
	}

	return Response{Job: resources.NewContactImportJob(job)}, nil
}

func (h Handler) status(ctx context.Context, req Request) (Response, error) {
	if req.JobID == "" {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "job_id is required"}
	}
	job, err := h.jobs.GetByID(ctx, req.JobID)
	if err != nil {
		return Response{}, err
	}
	return Response{Job: resources.NewContactImportJob(job)}, nil
}
