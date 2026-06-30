package transports

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/divyasree67/contact-import-api/handlers"
	loginhandler "github.com/divyasree67/contact-import-api/handlers/auth/login"
	contactimporthandler "github.com/divyasree67/contact-import-api/handlers/contact/importjob"
	contacthandler "github.com/divyasree67/contact-import-api/handlers/contact/manage"
	registerhandler "github.com/divyasree67/contact-import-api/handlers/register"
	usergethandler "github.com/divyasree67/contact-import-api/handlers/user/get"
	userlisthandler "github.com/divyasree67/contact-import-api/handlers/user/list"
)

type RouterConfig struct {
	Register *registerhandler.Handler
	Login    *loginhandler.Handler
	UserList *userlisthandler.Handler
	UserGet  *usergethandler.Handler
	Contact  *contacthandler.Handler
	Import   *contactimporthandler.Handler
}

type Router struct {
	config RouterConfig
	mux    *http.ServeMux
}

func NewRouter(config RouterConfig) http.Handler {
	router := &Router{config: config, mux: http.NewServeMux()}
	router.routes()
	return router.withJSON(router.mux)
}

func (r *Router) routes() {
	r.mux.HandleFunc("GET /health", r.health)
	r.mux.HandleFunc("POST /register", r.register)
	r.mux.HandleFunc("POST /auth/login", r.login)
	r.mux.HandleFunc("GET /users", r.listUsers)
	r.mux.HandleFunc("GET /users/{id}", r.getUser)
	r.mux.HandleFunc("GET /contacts", r.listContacts)
	r.mux.HandleFunc("POST /contacts", r.createContact)
	r.mux.HandleFunc("GET /contacts/{id}", r.getContact)
	r.mux.HandleFunc("POST /contacts/import", r.importContacts)
	r.mux.HandleFunc("GET /contacts/import/{id}", r.getContactImport)
}

func (r *Router) withJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, req)
	})
}

func (r *Router) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (r *Router) register(w http.ResponseWriter, req *http.Request) {
	var input registerhandler.Request
	if err := decode(req, &input); err != nil {
		writeError(w, err)
		return
	}
	response, err := r.config.Register.Handle(req.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, response)
}

func (r *Router) login(w http.ResponseWriter, req *http.Request) {
	var input loginhandler.Request
	if err := decode(req, &input); err != nil {
		writeError(w, err)
		return
	}
	response, err := r.config.Login.Handle(req.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (r *Router) listUsers(w http.ResponseWriter, req *http.Request) {
	response, err := r.config.UserList.Handle(req.Context(), userlisthandler.Request{})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (r *Router) getUser(w http.ResponseWriter, req *http.Request) {
	response, err := r.config.UserGet.Handle(req.Context(), usergethandler.Request{ID: req.PathValue("id")})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (r *Router) listContacts(w http.ResponseWriter, req *http.Request) {
	response, err := r.config.Contact.Handle(req.Context(), contacthandler.Request{
		Action: contacthandler.ActionList,
		UserID: req.URL.Query().Get("user_id"),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (r *Router) createContact(w http.ResponseWriter, req *http.Request) {
	var input contacthandler.Request
	if err := decode(req, &input); err != nil {
		writeError(w, err)
		return
	}
	input.Action = contacthandler.ActionCreate
	response, err := r.config.Contact.Handle(req.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, response)
}

func (r *Router) getContact(w http.ResponseWriter, req *http.Request) {
	response, err := r.config.Contact.Handle(req.Context(), contacthandler.Request{
		Action: contacthandler.ActionGet,
		ID:     req.PathValue("id"),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (r *Router) importContacts(w http.ResponseWriter, req *http.Request) {
	var input contactimporthandler.Request
	if err := decode(req, &input); err != nil {
		writeError(w, err)
		return
	}
	input.Action = contactimporthandler.ActionSubmit
	response, err := r.config.Import.Handle(req.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, response)
}

func (r *Router) getContactImport(w http.ResponseWriter, req *http.Request) {
	response, err := r.config.Import.Handle(req.Context(), contactimporthandler.Request{
		Action: contactimporthandler.ActionStatus,
		JobID:  req.PathValue("id"),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func decode(req *http.Request, target any) error {
	defer req.Body.Close()

	var data interface{}
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		return errInvalidJSON{err: err}
	}
	encoded, err := json.Marshal(toPascalCaseKeys(data))
	if err != nil {
		return errInvalidJSON{err: err}
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		return errInvalidJSON{err: err}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	status := handlers.HTTPStatus(err)
	message := err.Error()
	if status == http.StatusInternalServerError {
		message = "internal server error"
	}
	if errors.As(err, new(errInvalidJSON)) {
		status = http.StatusBadRequest
		message = "invalid JSON request"
	}
	writeJSON(w, status, map[string]string{"error": message})
}

type errInvalidJSON struct {
	err error
}

func (e errInvalidJSON) Error() string {
	return e.err.Error()
}
