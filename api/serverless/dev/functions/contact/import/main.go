package main

import (
	serverless "github.com/divyasree67/contact-import-api/api/serverless/dev"
	importhandler "github.com/divyasree67/contact-import-api/handlers/contact/importjob"
	"github.com/divyasree67/contact-import-api/resources"
	importtransport "github.com/divyasree67/contact-import-api/transports/json/contact/importjob"
)

func main() {
	handler := importhandler.NewHandler(
		resources.GetContactImportJobDataStorage(),
		resources.GetContactImportPublisher(),
	)
	transport := importtransport.NewUserHandler(handler)

	serverless.WrapHandler(transport)
}
