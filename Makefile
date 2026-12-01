SUBMODULE_DIR := cmd/add

.PHONY: lint test check build-add

lint:
	golangci-lint run ./...

test:
	go test ./... --count=1

check: lint test

build-add:
	go build -C $(SUBMODULE_DIR) -o add .
