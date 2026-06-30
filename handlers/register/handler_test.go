package register_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/divyasree67/contact-import-api/handlers"
	"github.com/divyasree67/contact-import-api/handlers/register"
	memorystore "github.com/divyasree67/contact-import-api/storage/memory"
)

func TestRegisterCreatesUser(t *testing.T) {
	handler := register.NewHandler(memorystore.NewUserStore())

	response, err := handler.Handle(context.Background(), register.Request{
		Name:     "Divya",
		Email:    "divya@example.com",
		Phone:    "9876543210",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	if response.User.ID == "" {
		t.Fatal("expected user id")
	}
	if response.User.Phone != "9876543210" {
		t.Fatalf("expected phone to be saved")
	}
}

func TestRegisterRejectsDuplicatePhone(t *testing.T) {
	handler := register.NewHandler(memorystore.NewUserStore())
	request := register.Request{Name: "Divya", Phone: "9876543210", Password: "secret123"}
	if _, err := handler.Handle(context.Background(), request); err != nil {
		t.Fatalf("first register: %v", err)
	}

	_, err := handler.Handle(context.Background(), request)
	statusErr, ok := err.(handlers.StatusError)
	if !ok || statusErr.Code != http.StatusConflict {
		t.Fatalf("expected conflict status error, got %v", err)
	}
}
