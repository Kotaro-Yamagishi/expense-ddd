.PHONY: test build run docker-up docker-down docker-reset seed web

test:
	go test -race ./...

build:
	go build ./...

run:
	go run cmd/main.go

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-reset:
	docker compose down -v
	docker compose up -d

mysql:
	docker compose exec mysql mysql -u app -ppassword expense_ddd

seed:
	docker compose exec mysql mysql -u app -ppassword expense_ddd < db/seed.sql

web:
	cd web && npm run dev
