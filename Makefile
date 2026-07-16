APP=agilesprint
IMAGE=agilesprint/api:1.1.0
VERSION=1.1.0

.PHONY: run test build docker-up docker-down docker-build docker-rebuild

run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build -o $(APP) ./cmd/server

docker-build:
	docker build -t $(IMAGE) -t agilesprint/api:latest \
		--build-arg VERSION=$(VERSION) \
		--build-arg GO_VERSION=1.26 .

docker-up:
	docker compose up --build -d

docker-rebuild:
	docker compose build --no-cache api
	docker compose up -d api nginx

docker-down:
	docker compose down
