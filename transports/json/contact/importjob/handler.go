package importjob

import (
	importhandler "github.com/divyasree67/contact-import-api/handlers/contact/importjob"
	transports "github.com/divyasree67/contact-import-api/transports/json"
)

type UserHandler struct {
	handler *importhandler.Handler
}

func NewUserHandler(handler *importhandler.Handler) *UserHandler {
	return &UserHandler{handler: handler}
}

var _ transports.AreaSectionSecurityHandler = (*UserHandler)(nil)

func (h UserHandler) Handle(c transports.AreaSectionSecurityContext) (int, any) {
	var req importhandler.Request
	if err := transports.UnmarshalFromSnakeCase(c, &req); err != nil {
		return transports.TransformUnmarshalRequestDataError(c, err)
	}
	response, err := h.handler.Handle(transports.NilSafeContext(c), req)
	if err != nil {
		return transports.TransformError(c, err)
	}
	return transports.MarshalAndReturn(c, response)
}
