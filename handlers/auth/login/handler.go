package login

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/divyasree67/contact-import-api/handlers"
	authhandler "github.com/divyasree67/contact-import-api/handlers/auth"
	"github.com/divyasree67/contact-import-api/resources"
	"github.com/divyasree67/contact-import-api/storage"
)

type Request struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type Response struct {
	Token     string         `json:"token"`
	ExpiresAt time.Time      `json:"expires_at"`
	User      resources.User `json:"user"`
}

type Handler struct {
	users       storage.UserStore
	sessions    storage.SessionStore
	sessionTime time.Duration
}

func NewHandler(users storage.UserStore, sessions storage.SessionStore, sessionTime time.Duration) *Handler {
	return &Handler{users: users, sessions: sessions, sessionTime: sessionTime}
}

func (h Handler) Handle(ctx context.Context, req Request) (Response, error) {
	phone := strings.TrimSpace(req.Phone)
	if phone == "" || req.Password == "" {
		return Response{}, handlers.StatusError{Code: http.StatusBadRequest, Message: "phone and password are required"}
	}

	user, err := h.users.GetByPhone(ctx, phone)
	if err != nil {
		return Response{}, handlers.StatusError{Code: http.StatusUnauthorized, Message: "invalid phone or password"}
	}
	if !user.Active {
		return Response{}, handlers.StatusError{Code: http.StatusUnauthorized, Message: "user is inactive"}
	}
	if !authhandler.VerifyPassword(user.PasswordHash, req.Password) {
		return Response{}, handlers.StatusError{Code: http.StatusUnauthorized, Message: "invalid phone or password"}
	}

	session := storage.Session{
		Token:     newToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(h.sessionTime),
	}
	session, err = h.sessions.Create(ctx, session)
	if err != nil {
		return Response{}, err
	}

	return Response{
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
		User:      resources.NewUser(user),
	}, nil
}

func newToken() string {
	var bytes [24]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "token_fallback"
	}
	return hex.EncodeToString(bytes[:])
}
