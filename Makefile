.PHONY: run test test_integration fmt install_swag generate_docs

run:
	@go run .

test:
	@go test -v ./...

test_integration:
	@go test -v -tags=all ./tests/...

fmt:
	@gofmt -w .

install_swag:
	@which swag >/dev/null 2>&1 || go install github.com/swaggo/swag/cmd/swag@latest
	@go mod tidy
	@go mod download

generate_docs: install_swag
	@swag init -g main.go
