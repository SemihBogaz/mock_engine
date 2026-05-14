.PHONY: run build test migrate down logs

run:
	docker-compose up --build

down:
	docker-compose down

logs:
	docker-compose logs -f api

build:
	cd search-service && go build -o ../bin/server ./cmd/server

test:
	cd search-service && go test ./...

migrate:
	docker-compose run --rm api ./server migrate
