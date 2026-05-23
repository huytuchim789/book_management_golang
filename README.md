# BookHub

Thư viện sách cá nhân — quản lý sách, mượn/trả, terminal UI. Xây theo **Clean Architecture**: domain không phụ thuộc framework, use case định nghĩa port, adapter implement chi tiết kỹ thuật.

**Stack:** Go · Bubble Tea (TUI) · SQLite · [sqlc](https://sqlc.dev) · [goose](https://github.com/pressly/goose)

---

## Quick start

Yêu cầu: Go 1.25+, `make` (Git Bash hoặc WSL trên Windows).

```bash
cd go_prj
make migrate          # goose up — tạo bookhub.db + bảng
make run              # migrate + mở TUI
```

Lần đầu chạy in ra **Session user ID** (UUID) — dùng mặc định khi mượn/trả sách.

---

## Kiến trúc

```
cmd/
  bookcli/     wiring: DB → repos → services → TUI/CLI

internal/
  domain/      Book, User, Loan, rules (CanLend, …)
  usecase/     BookService, UserService, ports (interfaces)
  adapter/
    tui/       Bubble Tea
    cli/       flags (--cli)
    persistence/
      sqlite/  sqlc repos + goose helper
      memory/  fake repos (unit test)

db/
  migrations/  goose — chạy lúc deploy/dev
  schema/      sqlc — schema đầy đủ để generate Go
  queries/     sqlc — SQL → type-safe methods
```

Luồng dependency:

```
domain  ←  usecase (ports)  ←  adapter (sqlite, tui, cli)  ←  cmd/bookcli
```

**Quy tắc:** `domain` và `usecase` không import `sqlcgen`, goose, hay bubbletea.

---

## Makefile

Chạy trong thư mục `go_prj/` (`make help` để xem đầy đủ).

### Database — migrate & rollback

| Lệnh | Mô tả |
|------|--------|
| `make migrate` | Apply migration pending (`goose up`) |
| `make migrate-up` | Giống `migrate` |
| `make migrate-status` | Migration nào đã chạy |
| `make migrate-version` | Version hiện tại |
| `make rollback` | Rollback **1** migration (`goose down`) |
| `make rollback-to VERSION=0` | Rollback về version (vd. `0` = gỡ hết) |
| `make migrate-reset` | Xóa `bookhub.db` + `migrate` lại |
| `make migrate-create NAME=add_notes` | Tạo file migration mới |

Alias cũ vẫn dùng được: `db-init`, `db-down`, `db-status`, `db-reset`.

```bash
make migrate
make migrate-status
make rollback              # lùi 1 bước
make rollback-to VERSION=0 # lùi về trước 00001
make migrate-create NAME=book_notes
```

### App & codegen

| Lệnh | Mô tả |
|------|--------|
| `make run` | `migrate` + TUI |
| `make sqlc` | Regenerate `sqlcgen/` |
| `make test` | `go test ./...` |

Biến:

| Biến | Mặc định | Ý nghĩa |
|------|----------|---------|
| `DBPATH` | `bookhub.db` | File SQLite (app đọc từ `.env` hoặc env) |
| `BOOKHUB_DB` | — | Alias, vẫn hỗ trợ |
| `DB` | `bookhub.db` | Makefile / goose (dùng `DBPATH` nếu set) |
| `MIGRATIONS` | `db/migrations` | Thư mục goose |

Copy `.env.example` → `.env`:

```env
DBPATH=bookhub.db
```

```powershell
$env:DBPATH = "D:\data\bookhub.db"
go run ./cmd/bookcli
make migrate DBPATH=D:\data\bookhub.db
```

App **không migrate khi khởi động** — chạy `make migrate` trước khi dùng.

---

## Database: goose + sqlc

Hai công cụ, hai việc khác nhau:

| | goose | sqlc |
|--|-------|------|
| **Khi nào** | Init / nâng cấp DB | Generate Go từ SQL |
| **Thư mục** | `db/migrations/` | `db/schema/` + `db/queries/` |
| **Lệnh** | `make migrate` | `make sqlc` |

Thêm cột/bảng mới:

1. `db/migrations/00002_....sql` — `-- +goose Up` / `Down`
2. Cập nhật `db/schema/` cho sqlc
3. `make sqlc` → sửa query/adapter nếu cần → `make migrate`

Chi tiết: **[docs/GOOSE.md](docs/GOOSE.md)**

Cài CLI (tùy chọn):

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
```

---

## TUI (mặc định)

```bash
make run
# hoặc: make db-init && go run ./cmd/bookcli
```

**Menu:** Browse · Add · View · Update · Delete · Active loans · Borrow · Return · Register member · Quit

| Phím | Hành động |
|------|-----------|
| ↑↓ | Di chuyển menu |
| Enter | Chọn |
| Tab / ↑↓ | Chuyển field (form) |
| Esc / b | Về menu |
| q | Thoát (từ menu) |

---

## CLI (flags)

```bash
make migrate

go run ./cmd/bookcli --cli list
go run ./cmd/bookcli --cli get -id 1
go run ./cmd/bookcli --cli add -id 4 -title "Dune" -author "Frank Herbert" -year 1965 -score 5 -status read
go run ./cmd/bookcli --cli update -id 4 -score 4
go run ./cmd/bookcli --cli remove -id 4
```

Status hợp lệ: `read` · `reading` · `not_read`

---

## Business rules

| Rule | Chi tiết |
|------|----------|
| Mượn sách | Chỉ `read` (`CanLend()`) |
| Sau khi mượn | Sách → `reading` |
| Sau khi trả | Sách → `read` |
| Một sách | Tối đa 1 loan `borrowed` cùng lúc |
| Session | Mỗi lần mở app = UUID mới, đăng ký member tự động |

---

## Test

```bash
make test
```

Use case test dùng fake/memory repo. Adapter sqlite test dùng `:memory:` + goose `up`.

---

## Cấu trúc repo (rút gọn)

```
go_prj/
├── cmd/bookcli/main.go
├── db/migrations/00001_init.sql
├── db/schema/001_init.sql
├── db/queries/{books,users,loans}.sql
├── docs/GOOSE.md
├── internal/domain/
├── internal/usecase/
├── internal/adapter/
├── sqlc.yaml
├── Makefile
└── bookhub.db          # gitignored
```

Module Go: `go-workshop` (root repo `Go/`). Từ root:

```bash
go run ./go_prj/cmd/bookcli
```

Khuyến nghị làm việc trong `go_prj/` và dùng `make`.
