.PHONY: run build tidy fresh

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

tidy:
	go mod tidy

fresh:
	rm -rf tmp
