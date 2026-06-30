package handlers

import (
	"errors"
	"net/http"
)

var (
	ErrInvalidInput  = errors.New("invalid input")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type StatusError struct {
	Code    int
	Message string
}

func (e StatusError) Error() string {
	return e.Message
}

func HTTPStatus(err error) int {
	var statusErr StatusError
	if errors.As(err, &statusErr) {
		return statusErr.Code
	}
	switch {
	case errors.Is(err, ErrInvalidInput):
		return http.StatusBadRequest
	case errors.Is(err, ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrAlreadyExists):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
