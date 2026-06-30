# Contact Import API

This is a Go REST API template focused on user access and contact management. It follows the same layered style as `cover-api`: config/wiring, use-case handlers, resources, storage interfaces, storage implementations, and JSON transport adapters.

## Features

- Register user
- Login user
- Get user by ID
- List users
- Create, get, and list contacts
- Contact import as an asynchronous background job
- Kafka publisher and consumer implementation for contact imports
- Password hashing with PBKDF2 from the Go standard library
- Token/session creation for login
- Cover-style layered structure without invitation, gift, or transaction modules
- Handler/resource/storage/transport separation
- In-memory storage for easy local running
- Tests for auth and HTTP endpoints

## Structure

```text
api/config                      app config and module wiring
api/serverless/dev              local/dev router composition
cmd/api                         runnable HTTP server entry point
cmd/contact-import-worker       Kafka consumer background worker
handlers/errors.go              shared HTTP/domain error mapping
handlers/auth/password.go       password hash and verify helpers
handlers/auth/login             login use case handler
handlers/register               register use case handler
handlers/contact/manage         contact create/list/get use case handler
handlers/contact/importjob      async contact import use case handler
handlers/user/list              list users use case handler
handlers/user/get               get user use case handler
messaging/kafka                 Kafka import publisher and consumer
resources/User.go               public API response resource
resources/Contact.go            contact and import job resources
storage/user_store.go           storage interfaces
storage/contact_store.go        contact and import job interfaces
storage/memory                  in-memory storage implementations
transports/json                 HTTP routes and JSON adapters
```

## Run

```bash
go run ./cmd/api
```

Server runs at:

```text
http://localhost:8080
```

## API

Register:

```bash
curl -X POST http://localhost:8080/register \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Divya",
    "email": "divya@example.com",
    "phone": "9876543210",
    "password": "secret123"
  }'
```

Login:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "phone": "9876543210",
    "password": "secret123"
  }'
```

List users:

```bash
curl http://localhost:8080/users
```

Get user:

```bash
curl http://localhost:8080/users/{id}
```

Create contact:

```bash
curl -X POST http://localhost:8080/contacts \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "usr_1",
    "name": "Anu",
    "phone": "9999999999",
    "city": "Kochi"
  }'
```

Start async contact import:

```bash
curl -X POST http://localhost:8080/contacts/import \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "usr_1",
    "contacts": [
      {"name": "Anu", "phone": "9999999999"},
      {"name": "Binu", "city": "Thrissur"}
    ]
  }'
```

Check import job:

```bash
curl http://localhost:8080/contacts/import/{job_id}
```

## Kafka import worker

Without Kafka config, the API uses an in-memory background worker so local demos work immediately.

With Kafka:

```bash
export KAFKA_BROKERS=localhost:9092
export KAFKA_CONTACT_IMPORT_TOPIC=contact-imports
export KAFKA_CONTACT_IMPORT_GROUP=user-access-contact-import-worker

go run ./cmd/api
go run ./cmd/contact-import-worker
```

## Test

```bash
go test ./...
```

## Notes

This project intentionally keeps in-memory storage as the default so reviewers can run it with no database setup. The storage and import queue layers are interfaces, so SQL storage or Kafka-only processing can be added without changing the handlers.
