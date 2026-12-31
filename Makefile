.PHONY: fmt lint test coverage

fmt:
	gofmt -l .

lint:
	golangci-lint run ./...

test:
	go test ./...

coverage:
	go test -cover ./...

build:
	go build -o bin/c4auth cmd/c4auth/main.go
