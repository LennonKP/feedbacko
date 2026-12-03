SHELL := /bin/bash
.DEFAULT_GOAL := help
-include .env

GOCACHE ?= $(CURDIR)/.cache/go-build
JWT_SECRET ?= uma-chave-local-com-mais-de-32-caracteres
WEB_ORIGIN ?= http://localhost:5173
POSTGRES_DB ?= feedbacko
POSTGRES_USER ?= feedbacko
POSTGRES_PASSWORD ?= feedbacko
DATABASE_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5432/$(POSTGRES_DB)?sslmode=disable
S3_ENDPOINT ?= http://localhost:9000
S3_BUCKET ?= feedbacko
S3_ACCESS_KEY ?= feedbacko
S3_SECRET_KEY ?= feedbacko-local-secret
S3_REGION ?= us-east-1

export MERCADOPAGO_ACCESS_TOKEN MERCADOPAGO_WEBHOOK_SECRET

export SMTP_ADDR SMTP_FROM SMTP_USER SMTP_PASSWORD

export JWT_SECRET WEB_ORIGIN POSTGRES_DB POSTGRES_USER POSTGRES_PASSWORD DATABASE_URL S3_ENDPOINT S3_BUCKET S3_ACCESS_KEY S3_SECRET_KEY S3_REGION

.PHONY: help install dev stop migrate create-user test test-integration build format clean

help: ## Mostra os comandos disponíveis
	@awk 'BEGIN {FS = ":.*## "; print "Comandos do Feedbacko:\n"} /^[a-zA-Z_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Instala as dependências do frontend
	pnpm --dir web install --frozen-lockfile

dev: _infra-up migrate ## Inicia infraestrutura, API e frontend
	@set -m; \
	GOCACHE=$(GOCACHE) go run ./cmd/api & api_pid=$$!; \
	pnpm --dir web dev & web_pid=$$!; \
	trap 'kill $$api_pid $$web_pid 2>/dev/null || true' EXIT INT TERM; \
	wait

stop: ## Encerra PostgreSQL e MinIO preservando os dados
	docker compose down

migrate: ## Aplica migrations PostgreSQL pendentes
	GOCACHE=$(GOCACHE) go run ./cmd/migrate

create-user: ## Cria/atualiza usuário; use TARGET=production para o Neon
	@set -euo pipefail; \
	database_url="$${DATABASE_URL}"; \
	if [[ '$(TARGET)' == 'production' ]]; then \
		source .env.deploy; database_url="$${MIGRATION_DATABASE_URL:?MIGRATION_DATABASE_URL ausente}"; \
	elif [[ -n '$(TARGET)' && '$(TARGET)' != 'local' ]]; then \
		echo 'TARGET deve ser local ou production.' >&2; exit 1; \
	fi; \
	account_name="$${ACCOUNT_NAME:-}"; account_email="$${ACCOUNT_EMAIL:-}"; account_password="$${ACCOUNT_PASSWORD:-}"; \
	tenant_name="$${TENANT_NAME:-}"; tenant_slug="$${TENANT_SLUG:-}"; \
	[[ -n "$$account_name" ]] || read -r -p 'Nome da pessoa: ' account_name; \
	[[ -n "$$account_email" ]] || read -r -p 'E-mail: ' account_email; \
	if [[ -z "$$account_password" ]]; then read -r -s -p 'Senha (mínimo 12 caracteres): ' account_password; echo; fi; \
	[[ -n "$$tenant_name" ]] || read -r -p 'Nome do estúdio: ' tenant_name; \
	[[ -n "$$tenant_slug" ]] || read -r -p 'Identificador do estúdio (ex: estudio-mare): ' tenant_slug; \
	ACCOUNT_NAME="$$account_name" ACCOUNT_EMAIL="$$account_email" ACCOUNT_PASSWORD="$$account_password" \
	TENANT_NAME="$$tenant_name" TENANT_SLUG="$$tenant_slug" DATABASE_URL="$$database_url" \
	GOCACHE=$(GOCACHE) go run ./cmd/create-user

test: ## Executa testes do backend e checagem TypeScript
	GOCACHE=$(GOCACHE) go test ./...
	pnpm --dir web lint

test-integration: _infra-up migrate ## Valida os adapters PostgreSQL e MinIO reais
	POSTGRES_INTEGRATION=1 MINIO_INTEGRATION=1 GOCACHE=$(GOCACHE) go test ./internal/adapters/postgres ./internal/adapters/objectstore -count=1

build: ## Gera o binário Go e o build de produção do frontend
	mkdir -p bin
	GOCACHE=$(GOCACHE) go build -buildvcs=false -o bin/feedbacko ./cmd/api
	pnpm --dir web build

format: ## Formata backend e frontend
	gofmt -w $$(rg --files -g '*.go')
	pnpm --dir web format

clean: ## Remove somente artefatos locais de build
	$(RM) -r bin web/dist .cache web/*.tsbuildinfo

_infra-up:
	docker compose up -d

# Isolated, fictional demo data. These values never use .env.deploy or production.
DEMO_DATABASE_URL := postgres://feedbacko:feedbacko-demo-only@127.0.0.1:55432/feedbacko_demo?sslmode=disable
DEMO_RUNTIME_ENV = MERCADOPAGO_ACCESS_TOKEN= MERCADOPAGO_WEBHOOK_SECRET= DATABASE_URL='$(DEMO_DATABASE_URL)' JWT_SECRET=feedbacko-local-demo-secret-with-32-characters WEB_ORIGIN=http://localhost:5173 ADDR=127.0.0.1:8080 PROXY_SECRET= S3_ENDPOINT=http://127.0.0.1:19000 S3_ACCESS_KEY=feedbacko S3_SECRET_KEY=feedbacko-demo-only S3_BUCKET=feedbacko-demo S3_REGION=us-east-1 SMTP_ADDR=127.0.0.1:11025 SMTP_FROM='Feedbacko Demo <convites@feedbacko.test>' SMTP_USER= SMTP_PASSWORD=

.PHONY: demo demo-infra demo-seed demo-stop demo-reset

demo-infra: ## Inicia banco, arquivos e caixa de e-mail isolados para demonstração
	docker compose --progress plain -f compose.demo.yaml up -d --wait

demo-seed: demo-infra ## Aplica migrations e cria cenários fictícios sem apagar alterações
	DATABASE_URL='$(DEMO_DATABASE_URL)' GOCACHE=$(GOCACHE) go run ./cmd/migrate
	DEMO_DATABASE_URL='$(DEMO_DATABASE_URL)' GOCACHE=$(GOCACHE) go run ./cmd/seed-demo

demo: demo-seed ## Abre a demonstração em http://localhost:5173 (e-mails em :18025)
	mkdir -p bin
	GOCACHE=$(GOCACHE) go build -buildvcs=false -o bin/feedbacko-demo ./cmd/api
	@set -m; \
	$(DEMO_RUNTIME_ENV) bin/feedbacko-demo & demo_api_pid=$$!; \
	(cd web && FEEDBACKO_API_TARGET=http://127.0.0.1:8080 exec node node_modules/vite/bin/vite.js --host 127.0.0.1 --port 5173 --strictPort) & demo_web_pid=$$!; \
	trap 'kill $$demo_api_pid $$demo_web_pid 2>/dev/null || true' EXIT INT TERM; \
	wait -n $$demo_api_pid $$demo_web_pid

demo-stop: ## Para os containers de demonstração, preservando os cenários
	docker compose -f compose.demo.yaml stop

demo-reset: ## Apaga SOMENTE os volumes de demonstração e recria os cenários
	docker compose -f compose.demo.yaml down --volumes
	$(MAKE) demo-seed
