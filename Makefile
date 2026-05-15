.PHONY: fix gen-api gen-mocks test-unit tu test-e2e e2e test loadtest seed up up-build down restart

export GOCACHE ?= $(CURDIR)/.cache/go-build
export GOMODCACHE ?= $(CURDIR)/.cache/go-mod
export GOLANGCI_LINT_CACHE ?= $(CURDIR)/.cache/golangci-lint

fix:
	-go mod tidy
	-go fix ./...
	-golangci-lint run --fix

gen-api:
	go tool ogen --target internal/api --config openapi/ogen.yaml --clean openapi/api.yaml 

gen-mocks:
	mockery

test-unit tu:
	go test ./internal/... -coverprofile=cover.out
	grep -v "/api/" cover.out > cover.out.tmp && mv cover.out.tmp cover.out
	go tool cover -func=cover.out
	rm cover.out

test-e2e e2e:
	$(eval PORT=$(shell sed -n 's/^PORT=//p' .env.test))
	docker compose --env-file .env.test -f docker-compose.test.yaml up -d --build
	API_URL="http://localhost:$(PORT)" go test ./tests -v -count=1 ; \
	EXIT_CODE=$$? ; \
	docker compose -f docker-compose.test.yaml down -v ; \
	exit $$EXIT_CODE

test:
	make test-unit
	make test-e2e

loadtest:
	docker compose --env-file .env.test -f docker-compose.test.yaml up -d --build
	go run cmd/loadtest/main.go --cmd=setup && \
	go run cmd/loadtest/main.go --cmd=test ; \
	EXIT_CODE=$$? ; \
	docker compose -f docker-compose.test.yaml down -v ; \
	exit $$EXIT_CODE

seed:
	docker compose --profile tools run --rm seeder

up:
	docker compose up -d

up-build:
	docker compose up -d --build

down:
	docker compose down

restart:
	docker compose down -v
	docker compose up -d --build
