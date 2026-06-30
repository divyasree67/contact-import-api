.PHONY: run worker test tidy

run:
	go run ./cmd/api

worker:
	go run ./cmd/contact-import-worker

test:
	go test ./...

tidy:
	go mod tidy
