package storage

import (
	"context"
	"time"
)

type User struct {
	ID           string
	Name         string
	Email        string
	Phone        string
	PasswordHash string
	Active       bool
	CreatedAt    time.Time
}

type Session struct {
	Token     string
	UserID    string
	ExpiresAt time.Time
}

type UserStore interface {
	Create(ctx context.Context, user User) (User, error)
	GetByID(ctx context.Context, id string) (User, error)
	GetByPhone(ctx context.Context, phone string) (User, error)
	List(ctx context.Context) ([]User, error)
}

type SessionStore interface {
	Create(ctx context.Context, session Session) (Session, error)
}
