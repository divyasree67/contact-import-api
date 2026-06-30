package main

import (
	"github.com/divyasree67/contact-import-api/api/config"
	serverless "github.com/divyasree67/contact-import-api/api/serverless/dev"
	loginhandler "github.com/divyasree67/contact-import-api/handlers/auth/login"
	"github.com/divyasree67/contact-import-api/resources"
	logintransport "github.com/divyasree67/contact-import-api/transports/json/auth/login"
)

func main() {
	handler := loginhandler.NewHandler(
		resources.GetUserDataStorage(),
		resources.GetUserSessionDataStorage(),
		config.Default().SessionTTL,
	)
	transport := logintransport.NewUserHandler(handler)

	serverless.WrapHandler(transport)
}
