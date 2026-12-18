SHELL := /bin/bash
.DEFAULT_GOAL := help
SERVICES := catalog cart orders loyalty
DC := docker compose
TOOLS := $(CURDIR)/.tools/bin
export PATH := $(TOOLS):$(PATH)

.PHONY: help setup up infra down restart ps logs build generate generate-check proto-lint fmt fmt-check tidy-check lint vet test test-race test-integration test-e2e migrate db-init check kafka-check compose-check docker-build load buf plugins
.PHONY: $(addprefix run-,$(SERVICES)) $(addprefix up-,$(SERVICES)) $(addprefix migrate-,$(SERVICES))

help:
	@printf '%s\n' \
	 'setup                  подготовить .env и проверить Docker' \
	 'up / infra             поднять весь проект / инфраструктуру с миграциями' \
	 'down / restart         остановить / перезапустить с сохранением данных' \
	 'ps / logs              состояние / последние 100 строк логов' \
	 'build / docker-build   собрать бинарники / образы' \
	 'generate               сгенерировать Go-код по proto' \
	 'generate-check         сверить gen/go с чистой генерацией' \
	 'proto-lint             проверить proto через Buf' \
	 'fmt / fmt-check        отформатировать Go / проверить формат' \
	 'tidy-check             проверить go.mod и go.sum' \
	 'lint / vet             запустить golangci-lint / go vet' \
	 'test / test-race       юнит-тесты / тесты с детектором гонок' \
	 'test-integration       проверить PostgreSQL в Testcontainers' \
	 'test-e2e               проверить запущенный проект и Kafka' \
	 'db-init / migrate      повторить инициализацию / применить миграции' \
	 'compose-check          проверить конфигурацию Compose' \
	 'kafka-check            отправить и прочитать тестовое сообщение' \
	 'load                   запустить k6 для readiness Catalog' \
	 'check                  полный гейт с изолированным запуском Compose' \
	 'run-<сервис>           запуск из WSL после make infra' \
	 'up-<сервис>            поднять сервис с зависимостями в Docker' \
	 'migrate-<сервис>       применить миграции одного сервиса' \
	 'Сервисы: $(SERVICES)'

setup:
	@test -f .env || cp .env.example .env
	@docker info >/dev/null
	@$(DC) version

up: setup
	$(DC) up -d --wait --wait-timeout 180 --build

infra: setup
	$(DC) up -d --wait --wait-timeout 120 postgres kafka
	$(DC) run --rm --no-deps kafka-init
	$(MAKE) migrate

down:
	$(DC) down

restart:
	$(MAKE) down
	$(MAKE) up

ps:
	$(DC) ps -a

logs:
	$(DC) logs --tail=100

build:
	go build -o .bin/ ./services/*/cmd/*

docker-build:
	$(DC) build

compose-check:
	$(DC) --profile load config --quiet

buf plugins:
	@bash deploy/tools.sh $@

generate: buf plugins
	buf generate

generate-check: buf plugins
	@set -e; temp=$$(mktemp -d); trap 'rm -r "$$temp"' EXIT; \
	buf generate -o "$$temp"; diff -ru gen/go "$$temp/gen/go"

proto-lint: buf
	buf lint
	buf format --exit-code -d

fmt:
	gofmt -w cmd internal services tests

fmt-check:
	@files=$$(gofmt -l cmd internal services tests) && { test -z "$$files" || { echo "$$files"; exit 1; }; }

tidy-check:
	go mod tidy -diff

lint:
	@bash deploy/tools.sh lint
	golangci-lint run --build-tags=integration,e2e ./...

vet:
	go vet -tags=integration,e2e ./...

test:
	go test ./...

test-race:
	go test -race ./...

test-integration:
	go test -count=1 -tags=integration ./tests/integration/...

test-e2e:
	bash deploy/local.sh test -count=1 -tags=e2e -v ./tests/e2e/...

kafka-check:
	$(DC) exec -T kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:29092 --describe --topic orders.order-placed.v1
	bash deploy/local.sh test -count=1 -tags=e2e -run '^TestKafkaRoundTrip$$' ./tests/e2e

db-init: setup
	$(DC) up -d --wait postgres
	$(DC) exec -T postgres bash /docker-entrypoint-initdb.d/001-init.sh

migrate: setup
	$(DC) up -d --wait postgres
	$(DC) build $(addprefix migrate-,$(SERVICES))
	@set -e; for s in $(SERVICES); do $(DC) run --rm --no-deps migrate-$$s; done

$(addprefix migrate-,$(SERVICES)): migrate-%: setup
	$(DC) up -d --wait postgres
	$(DC) run --build --rm --no-deps $@

$(addprefix up-,$(SERVICES)): up-%: setup
	$(DC) up -d --build --wait --wait-timeout 180 $*

$(addprefix run-,$(SERVICES)): run-%:
	go build -o .bin/$* ./services/$*/cmd/$*
	@bash deploy/local.sh $*

load:
	$(DC) run --rm k6

check: fmt-check tidy-check vet lint build test test-race proto-lint generate-check test-integration compose-check
	bash deploy/check-stack.sh
