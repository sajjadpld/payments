.PHONY: env
env:
	@cp .env.example .env
	@echo ".env generated"

.PHONY: build
build:
	@echo "[docker][build image]"
	@docker build . -t basecode:latest

.PHONY: run
run:
	@echo "[docker compose][init]"
	@docker compose -f docker-compose.yml up -d

.PHONY: down
down:
	@echo "[docker compose][down]"
	@docker compose -f docker-compose.yml down

.PHONY: swag
swag:
	@echo "[swagger] generating docs...\n"
	swag init -g main.go -o assets/docs
	@echo "\n[swagger] generating docs finieshed\n"

.PHONY: routes
routes: swag 