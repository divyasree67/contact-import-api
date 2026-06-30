package manage

import (
	contacthandler "github.com/divyasree67/contact-import-api/handlers/contact/manage"
	transports "github.com/divyasree67/contact-import-api/transports/json"
)

type UserHandler struct {
	handler *contacthandler.Handler
}

func NewUserHandler(handler *contacthandler.Handler) *UserHandler {
	return &UserHandler{handler: handler}
}

var _ transports.AreaSectionSecurityHandler = (*UserHandler)(nil)

func (h UserHandler) Handle(c transports.AreaSectionSecurityContext) (int, any) {
	var req contacthandler.Request
	if err := transports.UnmarshalFromSnakeCase(c, &req); err != nil {
		return transports.TransformUnmarshalRequestDataError(c, err)
	}
	response, err := h.handler.Handle(transports.NilSafeContext(c), req)
	if err != nil {
		return transports.TransformError(c, err)
	}
	return transports.MarshalAndReturn(c, response)
}
