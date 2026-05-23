# Book CLI — Clean Architecture (compact)

```
cmd/bookcli/          → wiring only
internal/domain/      → entities + rules
internal/usecase/     → BookService + UserService + ports
internal/adapter/
  cli/                → flag-based commands (--cli)
  tui/                → interactive terminal (default)
  persistence/memory/ → map store
```

## Run — TUI (default)

```bash
go run ./go_prj/cmd/bookcli
```

**Menu:** Browse · Add · View · Update · Delete · Active loans · Borrow · Return · Register member · Quit

| Keys | Action |
|------|--------|
| ↑↓ | Navigate menu |
| enter | Select |
| tab / ↑↓ | Move between form fields |
| esc | Back to menu |
| q | Quit (from menu) |

Demo data: users `alice`, `bob` — books `1` (1984, read), `3` (Clean Code, read) can be borrowed.

Each launch prints a new **session user ID** (UUID) and registers it as a member. Borrow/Return forms default to that ID.

## Run — CLI flags

```bash
go run ./go_prj/cmd/bookcli --cli list
go run ./go_prj/cmd/bookcli --cli add -id 4 -title "..." -author "..." -year 2000 -score 4 -status read
```

## Test

```bash
go test ./go_prj/... -count=1
```
