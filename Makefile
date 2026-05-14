.PHONY: run build test test-e2e migrate down logs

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

test-e2e:
	docker-compose -f docker-compose.test.yml up -d --wait; \
	cd search-service && go test -tags=e2e ./test/... -v; \
	cd $(CURDIR) && docker-compose -f docker-compose.test.yml down

migrate:
	docker-compose run --rm api ./server migrate
