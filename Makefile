.PHONY: build run test lint docker-up docker-down

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test -v -race -cover ./...

test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

logs:
	docker-compose logs -f app

mysql:
	docker-compose exec mysql mysql -u taskmanager -ptaskmanager taskmanager

redis:
	docker-compose exec redis redis-cli