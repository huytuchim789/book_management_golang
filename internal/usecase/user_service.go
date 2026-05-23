package usecase

import (
	"fmt"
	"go-workshop/go_prj/internal/domain"
	"time"
)

type UserService struct {
	userRepo UserRepository
	loanRepo LoanRepository
	bookRepo BookRepository
}

func NewUserService(userRepo UserRepository, loanRepo LoanRepository, bookRepo BookRepository) *UserService {
	return &UserService{userRepo: userRepo, loanRepo: loanRepo, bookRepo: bookRepo}
}

func (s *UserService) BorrowBook(userID, bookID string, returnDate time.Time) (domain.Loan, error) {
	book, err := s.bookRepo.FindByID(bookID)

	if err != nil {
		return domain.Loan{}, fmt.Errorf("error finding book: %w", err)
	}

	if !book.CanLend() {
		return domain.Loan{}, domain.ErrBookNotLendable
	}

	book, err = book.WithStatus(domain.StatusReading)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("error updating book status: %w", err)
	}

	loan, err := domain.NewLoan(bookID, userID, time.Now(), returnDate)
	if err != nil {
		return domain.Loan{}, err
	}

	loan, err = loan.WithStatus(domain.LoanStatusBorrowed)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("error updating loan status: %w", err)
	}

	loan, err = loan.WithBookID(bookID)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("update loan book id: %w", err)
	}

	loan, err = loan.WithUserID(userID)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("error updating loan user id: %w", err)
	}

	loan, err = loan.WithReturnDate(returnDate)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("error updating loan return date: %w", err)
	}

	if err = s.loanRepo.Save(loan); err != nil {
		return domain.Loan{}, fmt.Errorf("error saving loan: %w", err)
	}

	return loan, nil
}

func (s *UserService) ReturnBook(userID, bookID string) error {
	var err error

	loan, err := s.loanRepo.FindByBookIDAndUserID(bookID, userID)

	if err != nil {
		return fmt.Errorf("error finding loan: %w", err)
	}

	if loan.Status() != domain.LoanStatusBorrowed {
		return fmt.Errorf("book is not borrowed")
	}

	loan, err = loan.WithStatus(domain.LoanStatusReturned)

	if err != nil {
		return fmt.Errorf("update loan status: %w", err)
	}

	if err = s.loanRepo.Update(loan.BookID(), loan.UserID(), loan); err != nil {
		return err
	}

	book, err := s.bookRepo.FindByID(bookID)

	if err != nil {
		return fmt.Errorf("error finding book: %w", err)
	}

	book, err = book.WithStatus(domain.StatusRead)

	if err != nil {
		return fmt.Errorf("update book status: %w", err)
	}

	if err = s.bookRepo.Update(bookID, book); err != nil {
		return fmt.Errorf("error updating book: %w", err)
	}

	return nil
}
