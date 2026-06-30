package list

import (
	"context"

	"github.com/divyasree67/contact-import-api/resources"
	"github.com/divyasree67/contact-import-api/storage"
)

type Request struct{}

type Response struct {
	Users []resources.User
}

type Handler struct {
	users storage.UserStore
}

func NewHandler(users storage.UserStore) *Handler {
	return &Handler{users: users}
}

func (h Handler) Handle(ctx context.Context, _ Request) (Response, error) {
	users, err := h.users.List(ctx)
	if err != nil {
		return Response{}, err
	}
	out := make([]resources.User, 0, len(users))
	for _, user := range users {
		out = append(out, resources.NewUser(user))
	}
	return Response{Users: out}, nil
}
