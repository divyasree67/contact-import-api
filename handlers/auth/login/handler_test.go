package login_test

import (
	"context"
	"testing"
	"time"

	"github.com/divyasree67/contact-import-api/handlers/auth/login"
	"github.com/divyasree67/contact-import-api/handlers/register"
	memorystore "github.com/divyasree67/contact-import-api/storage/memory"
)

func TestLoginReturnsToken(t *testing.T) {
	users := memorystore.NewUserStore()
	sessions := memorystore.NewSessionStore()
	registerHandler := register.NewHandler(users)
	loginHandler := login.NewHandler(users, sessions, time.Hour)

	if _, err := registerHandler.Handle(context.Background(), register.Request{
		Name:     "Divya",
		Phone:    "9876543210",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register user: %v", err)
	}

	response, err := loginHandler.Handle(context.Background(), login.Request{
		Phone:    "9876543210",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if response.Token == "" {
		t.Fatal("expected login token")
	}
}
