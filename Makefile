.PHONY: up down build migrate migrate-up migrate-down test backend frontend dev logs clean

up:
	docker-compose up -d

down:
	docker-compose down

build:
	docker-compose build

migrate:
	cd backend && go run cmd/migrate/main.go

migrate-up:
	cd backend && migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	cd backend && migrate -path migrations -database "$(DATABASE_URL)" down

test:
	cd backend && go test ./...

backend:
	cd backend && go run cmd/api/main.go

frontend:
	cd frontend && npm run dev

logs:
	docker-compose logs -f

clean:
	docker-compose down -v
	docker system prune -f

dev:
	docker-compose up
