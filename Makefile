.PHONY: run test sqlc docker-up docker-down

run:
	go run ./cmd/server

test:
	go test ./...

sqlc:
	sqlc generate

docker-up:
	docker compose up --build

docker-down:
	docker compose down
