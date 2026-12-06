.PHONY: run build tidy theme

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

tidy:
	go mod tidy

# Rebuild tema (warna/font) dari source SCSS Mazer -> web/static/vendor/mazer/css
theme:
	cd theme && npm install && npm run build
