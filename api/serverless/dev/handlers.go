package dev

import (
	"encoding/json"
	"net/http"

	"github.com/divyasree67/contact-import-api/api/config"
	loginhandler "github.com/divyasree67/contact-import-api/handlers/auth/login"
	contactimporthandler "github.com/divyasree67/contact-import-api/handlers/contact/importjob"
	contacthandler "github.com/divyasree67/contact-import-api/handlers/contact/manage"
	registerhandler "github.com/divyasree67/contact-import-api/handlers/register"
	usergethandler "github.com/divyasree67/contact-import-api/handlers/user/get"
	userlisthandler "github.com/divyasree67/contact-import-api/handlers/user/list"
	kafkamessaging "github.com/divyasree67/contact-import-api/messaging/kafka"
	"github.com/divyasree67/contact-import-api/resources"
	"github.com/divyasree67/contact-import-api/storage"
	jsontransport "github.com/divyasree67/contact-import-api/transports/json"
)

type requestHandler interface {
	Handle(c jsontransport.AreaSectionSecurityContext) (int, any)
}

func NewRouter(cfg config.Config) http.Handler {
	users := resources.GetUserDataStorage()
	sessions := resources.GetUserSessionDataStorage()
	contacts := resources.GetContactDataStorage()
	publisher := newContactImportPublisher(cfg)

	return jsontransport.NewRouter(jsontransport.RouterConfig{
		Register: registerhandler.NewHandler(users),
		Login:    loginhandler.NewHandler(users, sessions, cfg.SessionTTL),
		UserList: userlisthandler.NewHandler(users),
		UserGet:  usergethandler.NewHandler(users),
		Contact:  contacthandler.NewHandler(contacts),
		Import: contactimporthandler.NewHandler(
			resources.GetContactImportJobDataStorage(),
			publisher,
		),
	})
}

func newContactImportPublisher(cfg config.Config) storage.ContactImportPublisher {
	if len(cfg.Kafka.Brokers) == 0 {
		return resources.GetContactImportPublisher()
	}
	publisher, err := kafkamessaging.NewContactImportPublisher(
		cfg.Kafka.Brokers,
		cfg.Kafka.ContactImportTopic,
	)
	if err != nil {
		return resources.GetContactImportPublisher()
	}
	return publisher
}

func WrapHandler(transportHandler requestHandler) {
	_ = transportHandler
}

func WriteResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	switch typed := data.(type) {
	case json.RawMessage:
		_, _ = w.Write(typed)
	case []byte:
		_, _ = w.Write(typed)
	default:
		_ = json.NewEncoder(w).Encode(typed)
	}
}
