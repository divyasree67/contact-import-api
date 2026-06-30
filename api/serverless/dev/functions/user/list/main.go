package main

import (
	serverless "github.com/divyasree67/contact-import-api/api/serverless/dev"
	userlisthandler "github.com/divyasree67/contact-import-api/handlers/user/list"
	"github.com/divyasree67/contact-import-api/resources"
	listtransport "github.com/divyasree67/contact-import-api/transports/json/user/list"
)

func main() {
	handler := userlisthandler.NewHandler(resources.GetUserDataStorage())
	transport := listtransport.NewUserHandler(handler)

	serverless.WrapHandler(transport)
}
