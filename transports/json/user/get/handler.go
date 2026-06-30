package get

import (
	usergethandler "github.com/divyasree67/contact-import-api/handlers/user/get"
	transports "github.com/divyasree67/contact-import-api/transports/json"
)

type UserHandler struct {
	handler *usergethandler.Handler
}

func NewUserHandler(handler *usergethandler.Handler) *UserHandler {
	return &UserHandler{handler: handler}
}

var _ transports.AreaSectionSecurityHandler = (*UserHandler)(nil)

func (h UserHandler) Handle(c transports.AreaSectionSecurityContext) (int, any) {
	response, err := h.handler.Handle(transports.NilSafeContext(c), usergethandler.Request{
		ID: c.GetParameter("id"),
	})
	if err != nil {
		return transports.TransformError(c, err)
	}
	return transports.MarshalAndReturn(c, response)
}
