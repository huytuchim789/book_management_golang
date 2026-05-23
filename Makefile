# BookHub — Makefile (run from go_prj/)

# SQLite file: override with DBPATH=... or DB=... or .env (see .env.example)
DB         ?= bookhub.db
ifneq ($(DBPATH),)
DB := $(DBPATH)
endif
MIGRATIONS ?= db/migrations
GOOSE      = go run github.com/pressly/goose/v3/cmd/goose@v3.27.1
GOOSE_CMD  = $(GOOSE) -dir $(MIGRATIONS) sqlite3 $(DB)

ifeq ($(OS),Windows_NT)
	RM = cmd /C if exist "$(DB)" del /Q "$(DB)"
else
	RM = rm -f $(DB)
endif

.PHONY: help
.PHONY: migrate migrate-up migration
.PHONY: rollback rollback-to migrate-down
.PHONY: migrate-status migrate-version migrate-reset migrate-create
.PHONY: sqlc test run

help:
	@echo "BookHub — database (goose CLI)"
	@echo "  make migrate          goose up"
	@echo "  make migrate-up       same as migrate"
	@echo "  make migrate-status   goose status"
	@echo "  make migrate-version  goose version"
	@echo "  make rollback         goose down (one step)"
	@echo "  make rollback-to VERSION=0   goose down-to"
	@echo "  make migrate-reset    delete $(DB) + migrate"
	@echo "  make migrate-create NAME=add_notes"
	@echo "  make run              migrate + TUI"
	@echo "  make sqlc / make test"
	@echo "  DB=$(DB)  (set DBPATH or DB to override)"

migrate migrate-up migration db-init:
	$(GOOSE_CMD) up

rollback migrate-down db-down:
	$(GOOSE_CMD) down

rollback-to:
ifndef VERSION
	$(error Set VERSION, e.g. make rollback-to VERSION=0)
endif
	$(GOOSE_CMD) down-to $(VERSION)

migrate-status db-status:
	$(GOOSE_CMD) status

migrate-version:
	$(GOOSE_CMD) version

migrate-reset db-reset:
	-$(RM)
	$(MAKE) migrate-up

migrate-create:
ifndef NAME
	$(error Usage: make migrate-create NAME=add_book_notes)
endif
	go run github.com/pressly/goose/v3/cmd/goose@v3.27.1 -dir $(MIGRATIONS) create $(NAME) sql

sqlc:
	sqlc generate

test:
	go test ./... -count=1

run: migrate-up
	go run ./cmd/bookcli
