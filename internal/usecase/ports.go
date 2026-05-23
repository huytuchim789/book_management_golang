package usecase

import "go-workshop/go_prj/internal/domain"

type BookRepository interface {
	Save(book domain.Book) error
	FindByID(id string) (domain.Book, error)
	FindAll() ([]domain.Book, error)
	Update(id string, book domain.Book) error
	Delete(id string) error
}

type LoanRepository interface {
	Save(loan domain.Loan) error
	FindByBookIDAndUserID(bookID, userID string) (domain.Loan, error)
	FindActiveByBookID(bookID string) (domain.Loan, error)
	FindAll() ([]domain.Loan, error)
	Update(bookID, userID string, loan domain.Loan) error
	Delete(bookID, userID string) error
}

type UserRepository interface {
	FindByID(id string) (domain.User, error)
	Save(user domain.User) error
}

type LoanBookTx interface {
	BorrowAtomic(loan domain.Loan, book domain.Book) error
	ReturnAtomic(loan domain.Loan, book domain.Book) error
}
