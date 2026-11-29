.PHONY: lint test check

lint:
	golangci-lint run ./...

test:
	go test ./...

check: lint test
