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
  bookcli/     wiring: DB → repos → services → TUI

internal/
  config/      DBPATH (.env)
  domain/      Book, User, Loan, rules (CanLend, …)
  usecase/     BookService, UserService, ports (interfaces)
  adapter/
    tui/       Bubble Tea
    persistence/
      sqlite/  sqlc repos

db/
  migrations/  goose
  schema/      sqlc
  queries/     sqlc
```

Luồng dependency:

```
domain  ←  usecase (ports)  ←  adapter (sqlite, tui)  ←  cmd/bookcli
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

```bash
make migrate
make migrate-status
make rollback
make rollback-to VERSION=0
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
| `BOOKHUB_DB` | — | Alias |
| `DB` | `bookhub.db` | Makefile / goose (ưu tiên `DBPATH` nếu set) |
| `MIGRATIONS` | `db/migrations` | Thư mục goose |

Copy `.env.example` → `.env`:

```env
DBPATH=bookhub.db
```

App **không migrate khi khởi động** — chạy `make migrate` trước khi dùng.

---

## Database: goose + sqlc

| | goose | sqlc |
|--|-------|------|
| **Thư mục** | `db/migrations/` | `db/schema/` + `db/queries/` |
| **Lệnh** | `make migrate` | `make sqlc` |

Thêm cột/bảng: migration mới → cập nhật `db/schema/` → `make sqlc` → `make migrate`.

---

## TUI

```bash
make run
# hoặc: make migrate && go run ./cmd/bookcli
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

Usecase test dùng fake repo **inline** trong package `usecase`. Adapter sqlite test dùng SQLite `:memory:` + schema file.

---

## Cấu trúc repo (rút gọn)

```
go_prj/
├── cmd/bookcli/main.go
├── db/migrations/00001_init.sql
├── db/schema/001_init.sql
├── db/queries/{books,users,loans}.sql
├── internal/config/
├── internal/domain/
├── internal/usecase/
├── internal/adapter/tui/
├── internal/adapter/persistence/sqlite/
├── sqlc.yaml
├── Makefile
└── bookhub.db          # gitignored
```

Module Go: `go-workshop`. Khuyến nghị làm việc trong `go_prj/` và dùng `make`.
