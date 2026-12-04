.PHONY: up down worker-logs migrate-up migrate-down monitoring test-backend build-frontend

up:
	docker compose up --build

down:
	docker compose down

worker-logs:
	docker compose logs -f worker

migrate-up:
	docker compose --profile migration run --rm migrate-up

migrate-down:
	docker compose --profile migration run --rm migrate-down

monitoring:
	OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 docker compose --profile monitoring up --build

test-backend:
	cd backend && go test ./...

build-frontend:
	cd frontend && npm install && npm run build
