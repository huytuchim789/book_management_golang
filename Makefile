DB      ?= bookhub.db
SCHEMA  ?= db/schema

.PHONY: help db-init db-reset sqlc test run

help:
	@echo "BookHub targets:"
	@echo "  make db-init   - create tables in $(DB) from $(SCHEMA)/*.sql"
	@echo "  make db-reset  - delete $(DB) and re-init"
	@echo "  make sqlc      - regenerate sqlcgen from SQL"
	@echo "  make test      - go test ./..."
	@echo "  make run       - db-init + TUI"

db-init:
	go run ./cmd/migrate -db $(DB) -dir $(SCHEMA)

db-reset:
	-$(RM) $(DB)
	$(MAKE) db-init

sqlc:
	sqlc generate

test:
	go test ./... -count=1

run: db-init
	go run ./cmd/bookcli
