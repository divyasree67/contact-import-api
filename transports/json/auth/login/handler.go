package login

import (
	loginhandler "github.com/divyasree67/contact-import-api/handlers/auth/login"
	transports "github.com/divyasree67/contact-import-api/transports/json"
)

type UserHandler struct {
	handler *loginhandler.Handler
}

func NewUserHandler(handler *loginhandler.Handler) *UserHandler {
	return &UserHandler{handler: handler}
}

var _ transports.AreaSectionSecurityHandler = (*UserHandler)(nil)

func (h UserHandler) Handle(c transports.AreaSectionSecurityContext) (int, any) {
	var req loginhandler.Request
	if err := transports.UnmarshalFromSnakeCase(c, &req); err != nil {
		return transports.TransformUnmarshalRequestDataError(c, err)
	}
	response, err := h.handler.Handle(transports.NilSafeContext(c), req)
	if err != nil {
		return transports.TransformError(c, err)
	}
	return transports.MarshalAndReturn(c, response)
}
