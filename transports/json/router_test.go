package transports_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	loginhandler "github.com/divyasree67/contact-import-api/handlers/auth/login"
	contactimporthandler "github.com/divyasree67/contact-import-api/handlers/contact/importjob"
	contacthandler "github.com/divyasree67/contact-import-api/handlers/contact/manage"
	registerhandler "github.com/divyasree67/contact-import-api/handlers/register"
	usergethandler "github.com/divyasree67/contact-import-api/handlers/user/get"
	userlisthandler "github.com/divyasree67/contact-import-api/handlers/user/list"
	memorystore "github.com/divyasree67/contact-import-api/storage/memory"
	jsontransport "github.com/divyasree67/contact-import-api/transports/json"
)

func newRouter() http.Handler {
	users := memorystore.NewUserStore()
	sessions := memorystore.NewSessionStore()
	contacts := memorystore.NewContactStore()
	jobs := memorystore.NewContactImportJobStore()
	return jsontransport.NewRouter(jsontransport.RouterConfig{
		Register: registerhandler.NewHandler(users),
		Login:    loginhandler.NewHandler(users, sessions, time.Hour),
		UserList: userlisthandler.NewHandler(users),
		UserGet:  usergethandler.NewHandler(users),
		Contact:  contacthandler.NewHandler(contacts),
		Import: contactimporthandler.NewHandler(
			jobs,
			memorystore.NewContactImportWorker(contacts, jobs),
		),
	})
}

func TestRegisterAndLoginHTTP(t *testing.T) {
	router := newRouter()

	registerBody := bytes.NewBufferString(`{"name":"Divya","phone":"9876543210","password":"secret123"}`)
	req := httptest.NewRequest(http.MethodPost, "/register", registerBody)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	loginBody := bytes.NewBufferString(`{"phone":"9876543210","password":"secret123"}`)
	req = httptest.NewRequest(http.MethodPost, "/auth/login", loginBody)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestListUsersHTTP(t *testing.T) {
	router := newRouter()

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestCreateContactHTTP(t *testing.T) {
	router := newRouter()

	body := bytes.NewBufferString(`{"user_id":"usr_1","name":"Anu","phone":"9999999999","city":"Kochi"}`)
	req := httptest.NewRequest(http.MethodPost, "/contacts", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestImportContactsHTTP(t *testing.T) {
	router := newRouter()

	body := bytes.NewBufferString(`{"user_id":"usr_1","contacts":[{"name":"Anu","phone":"9999999999"},{"name":"Binu","city":"Thrissur"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/contacts/import", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", rec.Code, rec.Body.String())
	}
}
