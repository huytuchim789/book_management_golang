package sqlite

import (
	"database/sql"
	"os"
	"testing"

	_ "modernc.org/sqlite"

	"go-workshop/go_prj/internal/domain"
)

func TestBookRepo_SaveAndFind(t *testing.T) {
	db := openTestDB(t)
	repo := NewBookRepo(db)

	author, err := domain.NewAuthor("1", "George Orwell")
	if err != nil {
		t.Fatal(err)
	}
	book, err := domain.NewBook("1", "1984", domain.StatusRead, author, 1949, 5)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Save(book); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := repo.Save(book); err != domain.ErrBookAlreadyExists {
		t.Fatalf("expected ErrBookAlreadyExists, got %v", err)
	}

	got, err := repo.FindByID("1")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.Title() != "1984" {
		t.Fatalf("title = %q", got.Title())
	}

	if _, err := repo.FindByID("missing"); err != domain.ErrBookNotFound {
		t.Fatalf("expected ErrBookNotFound, got %v", err)
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	schema, err := os.ReadFile("../../../../db/schema/001_init.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("schema: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
