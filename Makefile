.PHONY: fmt lint test

fmt:
	gofmt -l .

lint:
	golangci-lint run ./...

test:
	go test ./...
