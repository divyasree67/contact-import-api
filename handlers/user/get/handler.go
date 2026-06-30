package get

import (
	"context"
	"net/http"

	"github.com/divyasree67/contact-import-api/handlers"
	"github.com/divyasree67/contact-import-api/resources"
	"github.com/divyasree67/contact-import-api/storage"
)

type Request struct {
	ID string
}

type Response struct {
	User resources.User
}

type Handler struct {
	users storage.UserStore
}

func NewHandler(users storage.UserStore) *Handler {
	return &Handler{users: users}
}

func (h Handler) Handle(ctx context.Context, req Request) (Response, error) {
	if req.ID == "" {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "user id is required"}
	}
	user, err := h.users.GetByID(ctx, req.ID)
	if err != nil {
		return Response{}, err
	}
	return Response{User: resources.NewUser(user)}, nil
}
