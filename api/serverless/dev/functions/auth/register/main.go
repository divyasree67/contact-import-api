package main

import (
	serverless "github.com/divyasree67/contact-import-api/api/serverless/dev"
	registerhandler "github.com/divyasree67/contact-import-api/handlers/register"
	"github.com/divyasree67/contact-import-api/resources"
	registertransport "github.com/divyasree67/contact-import-api/transports/json/register"
)

func main() {
	handler := registerhandler.NewHandler(resources.GetUserDataStorage())
	transport := registertransport.NewUserHandler(handler)

	serverless.WrapHandler(transport)
}
