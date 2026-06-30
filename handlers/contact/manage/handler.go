package manage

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
	ActionCreate Action = "create"
	ActionList   Action = "list"
	ActionGet    Action = "get"
)

type Request struct {
	Action   Action
	ID       string
	UserID   string
	Name     string
	Email    string
	Phone    string
	Address1 string
	Address2 string
	City     string
}

type Response struct {
	Contact  *resources.Contact
	Contacts []resources.Contact
}

type Handler struct {
	contacts storage.ContactStore
}

func NewHandler(contacts storage.ContactStore) *Handler {
	return &Handler{contacts: contacts}
}

func (h Handler) Handle(ctx context.Context, req Request) (Response, error) {
	switch req.Action {
	case ActionCreate:
		return h.create(ctx, req)
	case ActionGet:
		return h.get(ctx, req)
	case "", ActionList:
		return h.list(ctx, req)
	default:
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "invalid contact action"}
	}
}

func (h Handler) create(ctx context.Context, req Request) (Response, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "name is required"}
	}

	now := time.Now().UTC()
	created, err := h.contacts.Create(ctx, storage.Contact{
		UserID:    strings.TrimSpace(req.UserID),
		Name:      name,
		Email:     strings.TrimSpace(req.Email),
		Phone:     strings.TrimSpace(req.Phone),
		Address1:  strings.TrimSpace(req.Address1),
		Address2:  strings.TrimSpace(req.Address2),
		City:      strings.TrimSpace(req.City),
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return Response{}, err
	}
	contact := resources.NewContact(created)
	return Response{Contact: &contact}, nil
}

func (h Handler) get(ctx context.Context, req Request) (Response, error) {
	if req.ID == "" {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "id is required"}
	}
	contact, err := h.contacts.GetByID(ctx, req.ID)
	if err != nil {
		return Response{}, err
	}
	resource := resources.NewContact(contact)
	return Response{Contact: &resource}, nil
}

func (h Handler) list(ctx context.Context, req Request) (Response, error) {
	contacts, err := h.contacts.List(ctx, req.UserID)
	if err != nil {
		return Response{}, err
	}
	out := make([]resources.Contact, 0, len(contacts))
	for _, contact := range contacts {
		out = append(out, resources.NewContact(contact))
	}
	return Response{Contacts: out}, nil
}
