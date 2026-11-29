.PHONY: lint test check

lint:
	golangci-lint run ./...

test:
	go test ./... --count=1

check: lint test
