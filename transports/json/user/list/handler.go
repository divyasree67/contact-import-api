package list

import (
	userlisthandler "github.com/divyasree67/contact-import-api/handlers/user/list"
	transports "github.com/divyasree67/contact-import-api/transports/json"
)

type UserHandler struct {
	handler *userlisthandler.Handler
}

func NewUserHandler(handler *userlisthandler.Handler) *UserHandler {
	return &UserHandler{handler: handler}
}

var _ transports.AreaSectionSecurityHandler = (*UserHandler)(nil)

func (h UserHandler) Handle(c transports.AreaSectionSecurityContext) (int, any) {
	response, err := h.handler.Handle(transports.NilSafeContext(c), userlisthandler.Request{})
	if err != nil {
		return transports.TransformError(c, err)
	}
	return transports.MarshalAndReturn(c, response)
}
