.PHONY: up down logs generate-api cov mock

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

generate-api:
	./scripts/generate.sh

cov:
	go test -cover ./...

mock:
	mockery
