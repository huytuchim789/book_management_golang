package usecase

import (
	"errors"
	"testing"
	"time"

	"go-workshop/go_prj/internal/domain"
)

type fakeUserRepo struct {
	users map[string]domain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[string]domain.User)}
}

func (f *fakeUserRepo) Save(user domain.User) error {
	f.users[user.UUID()] = user
	return nil
}

func (f *fakeUserRepo) FindByID(id string) (domain.User, error) {
	user, ok := f.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, nil
}

type fakeLoanRepo struct {
	loans map[string]domain.Loan
}

func newFakeLoanRepo() *fakeLoanRepo {
	return &fakeLoanRepo{loans: make(map[string]domain.Loan)}
}

func loanKey(bookID, userID string) string {
	return bookID + "|" + userID
}

func (f *fakeLoanRepo) Save(loan domain.Loan) error {
	if _, err := f.FindActiveByBookID(loan.BookID()); err == nil {
		return domain.ErrBookAlreadyOnLoan
	} else if !errors.Is(err, domain.ErrLoanNotFound) {
		return err
	}
	f.loans[loanKey(loan.BookID(), loan.UserID())] = loan
	return nil
}

func (f *fakeLoanRepo) FindByBookIDAndUserID(bookID, userID string) (domain.Loan, error) {
	loan, ok := f.loans[loanKey(bookID, userID)]
	if !ok {
		return domain.Loan{}, domain.ErrLoanNotFound
	}
	return loan, nil
}

func (f *fakeLoanRepo) FindActiveByBookID(bookID string) (domain.Loan, error) {
	for _, loan := range f.loans {
		if loan.BookID() == bookID && loan.Status() == domain.LoanStatusBorrowed {
			return loan, nil
		}
	}
	return domain.Loan{}, domain.ErrLoanNotFound
}

func (f *fakeLoanRepo) FindAll() ([]domain.Loan, error) {
	out := make([]domain.Loan, 0, len(f.loans))
	for _, loan := range f.loans {
		out = append(out, loan)
	}
	return out, nil
}

func (f *fakeLoanRepo) Update(bookID, userID string, loan domain.Loan) error {
	key := loanKey(bookID, userID)
	if _, ok := f.loans[key]; !ok {
		return domain.ErrLoanNotFound
	}
	f.loans[key] = loan
	return nil
}

func (f *fakeLoanRepo) Delete(bookID, userID string) error {
	key := loanKey(bookID, userID)
	if _, ok := f.loans[key]; !ok {
		return domain.ErrLoanNotFound
	}
	delete(f.loans, key)
	return nil
}

type fakeClock struct {
	now time.Time
}

func (f fakeClock) Now() time.Time {
	return f.now
}

func seedReadableBook(t *testing.T, books BookRepository, id string) {
	t.Helper()
	author, err := domain.NewAuthor("a1", "Author")
	if err != nil {
		t.Fatal(err)
	}
	book, err := domain.NewBook(id, "Title", domain.StatusRead, author, 2020, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := books.Save(book); err != nil {
		t.Fatal(err)
	}
}

func TestUserServiceBorrowAndReturn(t *testing.T) {
	books := newFakeRepo()
	loans := newFakeLoanRepo()
	users := newFakeUserRepo()

	user, err := domain.NewUserWithID("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := users.Save(user); err != nil {
		t.Fatal(err)
	}

	seedReadableBook(t, books, "book-1")

	now := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	svc := NewUserService(users, loans, books, fakeClock{now: now})

	returnDate := now.AddDate(0, 0, 14)
	loan, err := svc.BorrowBook("user-1", "book-1", returnDate)
	if err != nil {
		t.Fatal(err)
	}
	if loan.Status() != domain.LoanStatusBorrowed {
		t.Fatalf("loan status=%q", loan.Status())
	}

	book, err := books.FindByID("book-1")
	if err != nil {
		t.Fatal(err)
	}
	if book.Status() != domain.StatusReading {
		t.Fatalf("book status=%q want reading", book.Status())
	}

	if err := svc.ReturnBook("user-1", "book-1"); err != nil {
		t.Fatal(err)
	}

	book, err = books.FindByID("book-1")
	if err != nil {
		t.Fatal(err)
	}
	if book.Status() != domain.StatusRead {
		t.Fatalf("book status=%q want read", book.Status())
	}
}

func TestUserServiceBorrowTwiceFails(t *testing.T) {
	books := newFakeRepo()
	loans := newFakeLoanRepo()
	users := newFakeUserRepo()

	user, _ := domain.NewUserWithID("user-1")
	_ = users.Save(user)
	seedReadableBook(t, books, "book-1")

	now := time.Now()
	svc := NewUserService(users, loans, books, fakeClock{now: now})

	due := now.AddDate(0, 0, 7)
	if _, err := svc.BorrowBook("user-1", "book-1", due); err != nil {
		t.Fatal(err)
	}
	_, err := svc.BorrowBook("user-1", "book-1", due)
	if !errors.Is(err, domain.ErrBookAlreadyOnLoan) {
		t.Fatalf("got err=%v", err)
	}
}

func TestUserServiceBorrowNotLendable(t *testing.T) {
	books := newFakeRepo()
	loans := newFakeLoanRepo()
	users := newFakeUserRepo()

	user, _ := domain.NewUserWithID("user-1")
	_ = users.Save(user)

	author, _ := domain.NewAuthor("a1", "Author")
	book, _ := domain.NewBook("book-1", "Title", domain.StatusNotRead, author, 2020, 4)
	_ = books.Save(book)

	svc := NewUserService(users, loans, books, fakeClock{now: time.Now()})
	_, err := svc.BorrowBook("user-1", "book-1", time.Now().AddDate(0, 0, 7))
	if !errors.Is(err, domain.ErrBookNotLendable) {
		t.Fatalf("got err=%v", err)
	}
}

func TestUserServiceBorrowUnknownUser(t *testing.T) {
	books := newFakeRepo()
	loans := newFakeLoanRepo()
	users := newFakeUserRepo()
	seedReadableBook(t, books, "book-1")

	svc := NewUserService(users, loans, books, fakeClock{now: time.Now()})
	_, err := svc.BorrowBook("missing", "book-1", time.Now().AddDate(0, 0, 7))
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("got err=%v", err)
	}
}
