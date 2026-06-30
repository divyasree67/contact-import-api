package register

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/divyasree67/contact-import-api/handlers"
	authhandler "github.com/divyasree67/contact-import-api/handlers/auth"
	"github.com/divyasree67/contact-import-api/resources"
	"github.com/divyasree67/contact-import-api/storage"
)

type Request struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type Response struct {
	User resources.User `json:"user"`
}

type Handler struct {
	users storage.UserStore
}

func NewHandler(users storage.UserStore) *Handler {
	return &Handler{users: users}
}

func (h Handler) Handle(ctx context.Context, req Request) (Response, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)
	if name == "" || phone == "" || req.Password == "" {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "name, phone and password are required"}
	}
	if len(req.Password) < 6 {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "password must be at least 6 characters"}
	}

	hash, err := authhandler.HashPassword(req.Password)
	if err != nil {
		return Response{}, fmt.Errorf("hash password: %w", err)
	}

	created, err := h.users.Create(ctx, storage.User{
		ID:           newID("usr"),
		Name:         name,
		Email:        email,
		Phone:        phone,
		PasswordHash: hash,
		Active:       true,
		CreatedAt:    time.Now().UTC(),
	})
	if err != nil {
		if err == handlers.ErrAlreadyExists {
			return Response{}, handlers.StatusError{Code: http.StatusConflict, Message: "phone already exists"}
		}
		return Response{}, err
	}

	return Response{User: resources.NewUser(created)}, nil
}

func newID(prefix string) string {
	var bytes [8]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return prefix + "_fallback"
	}
	return prefix + "_" + hex.EncodeToString(bytes[:])
}
