BINARY := server
CMD := ./cmd/server

.PHONY: run build tidy

run:
	go run $(CMD)/main.go

build:
	go build -o bin/$(BINARY) $(CMD)

tidy:
	go mod tidy
