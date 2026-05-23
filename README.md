# Book CLI — Clean Architecture (compact)

```
cmd/bookcli/          → wiring only
cmd/migrate/          → init DB from db/schema/*.sql
internal/domain/      → entities + rules
internal/usecase/     → BookService + UserService + ports
internal/adapter/
  cli/                → flag-based commands (--cli)
  tui/                → interactive terminal (default)
  persistence/
    memory/           → in-memory (tests)
    sqlite/           → SQLite adapter + sqlc generated code
db/
  schema/             → SQL schema (001_init.sql, ...)
  queries/            → sqlc query files
sqlc.yaml             → sqlc config
Makefile              → db-init, run, test, sqlc
```

## Database init (required once)

App **does not** migrate on startup. Init tables first:

```bash
cd go_prj
make db-init          # creates bookhub.db + tables
make db-reset         # delete DB and re-init
```

Or manually:

```bash
cd go_prj
go run ./cmd/migrate -db bookhub.db -dir db/schema
```

Add new schema as `db/schema/002_....sql` — files run in sorted order.

## Run — TUI (default)

```bash
cd go_prj
make run              # db-init + TUI
# or: make db-init && go run ./cmd/bookcli
```

**Menu:** Browse · Add · View · Update · Delete · Active loans · Borrow · Return · Register member · Quit

| Keys | Action |
|------|--------|
| ↑↓ | Navigate menu |
| enter | Select |
| tab / ↑↓ | Move between form fields |
| esc | Back to menu |
| q | Quit (from menu) |

Each launch prints a new **session user ID** (UUID) and registers it as a member. Borrow/Return forms default to that ID.

## Run — CLI flags

```bash
go run ./cmd/bookcli --cli list
go run ./cmd/bookcli --cli add -id 4 -title "..." -author "..." -year 2000 -score 4 -status read
```

## sqlc

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
cd go_prj && make sqlc
```

Generated code: `internal/adapter/persistence/sqlite/sqlcgen/` — do not edit by hand.

## Test

```bash
cd go_prj && make test
```
