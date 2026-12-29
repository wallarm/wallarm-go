all: test

test:
	go test ./... -v -timeout=30s -parallel=4 -race

vet:
	go vet ./...

lint:
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
	@golangci-lint run

cover:
	go test ./... -race -coverprofile=coverage.txt -covermode=atomic

.PHONY: test vet lint cover
