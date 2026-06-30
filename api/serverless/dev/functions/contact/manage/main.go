package main

import (
	serverless "github.com/divyasree67/contact-import-api/api/serverless/dev"
	contacthandler "github.com/divyasree67/contact-import-api/handlers/contact/manage"
	"github.com/divyasree67/contact-import-api/resources"
	contacttransport "github.com/divyasree67/contact-import-api/transports/json/contact/manage"
)

func main() {
	handler := contacthandler.NewHandler(resources.GetContactDataStorage())
	transport := contacttransport.NewUserHandler(handler)

	serverless.WrapHandler(transport)
}
