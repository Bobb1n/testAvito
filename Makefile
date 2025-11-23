.PHONY: build run test-integration test-integration-fast lint migrate-up migrate-down clean docker-up docker-down docker-logs load-test

build:
	go build -o bin/app ./cmd/app
	go build -o bin/migrate ./cmd/migrate

run:
	docker-compose up -d --build

test-integration-fast:
	cd tests/integration && go test -v -count=1 ./...

test-integration:
	-docker-compose up -d postgres
	@sleep 3
	cd tests/integration && go test -v -count=1 ./...

lint:
	golangci-lint run ./...

migrate-up:
	go run ./cmd/migrate/main.go -command up -create-db

migrate-down:
	go run ./cmd/migrate/main.go -command down

clean:
	rm -rf bin/
	rm -f *.exe
	go clean

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

load-test:
	@go run ./tests/load -url http://localhost:8080 -prepare -teams 20 -users-per-team 10
	@sleep 2
	@go run ./tests/load -url http://localhost:8080 -rps 5 -duration 5s -prepare=false

