.PHONY: up down run build test clean logs

up:
	@echo "Starting infrastructure (MySQL & Redis)..."
	docker compose up -d

down:
	@echo "Stopping infrastructure..."
	docker compose down

run:
	@echo "Starting the AI Worker..."
	go run cmd/worker/main.go

build:
	@echo "Building the worker binary..."
	go build -o bin/worker cmd/worker/main.go

test:
	@echo "Running unit tests..."
	go test -v ./...

clean:
	@echo "Cleaning up..."
	rm -rf bin/

logs:
	@echo "Tailing infrastructure logs..."
	docker compose logs -f