package usecase

import (
	"errors"
	"testing"

	"go-workshop/go_prj/internal/domain"
)

type fakeRepo struct {
	books map[string]domain.Book
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{books: make(map[string]domain.Book)}
}

func (f *fakeRepo) Save(book domain.Book) error {
	if _, ok := f.books[book.ID()]; ok {
		return domain.ErrBookAlreadyExists
	}
	f.books[book.ID()] = book
	return nil
}

func (f *fakeRepo) FindByID(id string) (domain.Book, error) {
	book, ok := f.books[id]
	if !ok {
		return domain.Book{}, domain.ErrBookNotFound
	}
	return book, nil
}

func (f *fakeRepo) FindAll() ([]domain.Book, error) {
	out := make([]domain.Book, 0, len(f.books))
	for _, book := range f.books {
		out = append(out, book)
	}
	return out, nil
}

func (f *fakeRepo) Update(id string, book domain.Book) error {
	if _, ok := f.books[id]; !ok {
		return domain.ErrBookNotFound
	}
	f.books[id] = book
	return nil
}

func (f *fakeRepo) Delete(id string) error {
	if _, ok := f.books[id]; !ok {
		return domain.ErrBookNotFound
	}
	delete(f.books, id)
	return nil
}

func TestBookServiceCreateAndGet(t *testing.T) {
	svc := NewBookService(newFakeRepo())

	created, err := svc.Create(CreateBookInput{
		ID: "1", Title: "1984", AuthorID: "a1", AuthorName: "Orwell",
		Status: domain.StatusRead, Year: 1949, Score: 5,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get(created.ID())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title() != "1984" {
		t.Fatalf("title=%q", got.Title())
	}
}

func TestBookServiceDeleteNotFound(t *testing.T) {
	svc := NewBookService(newFakeRepo())
	err := svc.Delete("missing")
	if !errors.Is(err, domain.ErrBookNotFound) {
		t.Fatalf("got err=%v", err)
	}
}
