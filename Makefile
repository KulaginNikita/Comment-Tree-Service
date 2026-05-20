.PHONY: build run test race vet docker-up docker-down tidy

APP_NAME=commenttree
CONFIG_PATH=config/config.yml

build:
	go build -o bin/$(APP_NAME) ./cmd/commenttree

run: build
	./bin/$(APP_NAME) --config $(CONFIG_PATH)

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

tidy:
	go mod tidy

