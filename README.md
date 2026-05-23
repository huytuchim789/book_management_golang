# Book CLI — Clean Architecture (compact)

```
cmd/bookcli/          → wiring only
internal/domain/      → entities + rules
internal/usecase/     → BookService + BookRepository port
internal/adapter/
  cli/                → flag-based commands (--cli)
  tui/                → interactive terminal (default)
  persistence/memory/ → map store
```

## Run — TUI (default)

```bash
go run ./go_prj/cmd/bookcli
```

Menu: **List · Add · Get · Update · Delete · Quit**

- Form: `tab`/`↑↓` chuyển field, `enter` submit, `esc` về menu
- Delete: nhập ID → `y` xác nhận
- List/result: `esc` về menu

## Run — CLI flags

```bash
go run ./go_prj/cmd/bookcli --cli add -id 1 -title "1984" -author "Orwell" -year 1949 -score 5 -status read
go run ./go_prj/cmd/bookcli --cli list
go run ./go_prj/cmd/bookcli --cli get -id 1
go run ./go_prj/cmd/bookcli --cli update -id 1 -title "1984 updated"
go run ./go_prj/cmd/bookcli --cli remove -id 1
```

## Test

```bash
go test ./go_prj/... -count=1
```
