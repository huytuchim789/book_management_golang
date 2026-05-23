package usecase

import (
	"errors"
	"fmt"
	"time"

	"go-workshop/go_prj/internal/domain"
)

type UserService struct {
	userRepo UserRepository
	loanRepo LoanRepository
	bookRepo BookRepository
	clock    Clock
}

func NewUserService(userRepo UserRepository, loanRepo LoanRepository, bookRepo BookRepository, clock Clock) *UserService {
	if clock == nil {
		clock = RealClock{}
	}
	return &UserService{
		userRepo: userRepo,
		loanRepo: loanRepo,
		bookRepo: bookRepo,
		clock:    clock,
	}
}

func (s *UserService) BorrowBook(userID, bookID string, returnDate time.Time) (domain.Loan, error) {
	if _, err := s.userRepo.FindByID(userID); err != nil {
		return domain.Loan{}, fmt.Errorf("find user: %w", err)
	}

	book, err := s.bookRepo.FindByID(bookID)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("find book: %w", err)
	}

	if _, err := s.loanRepo.FindActiveByBookID(bookID); err == nil {
		return domain.Loan{}, domain.ErrBookAlreadyOnLoan
	} else if !errors.Is(err, domain.ErrLoanNotFound) {
		return domain.Loan{}, fmt.Errorf("find active loan: %w", err)
	}

	if !book.CanLend() {
		return domain.Loan{}, domain.ErrBookNotLendable
	}

	now := s.clock.Now()
	loan, err := domain.NewLoan(bookID, userID, now, returnDate)
	if err != nil {
		return domain.Loan{}, err
	}

	loan, err = loan.WithStatus(domain.LoanStatusBorrowed)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("loan status: %w", err)
	}

	if err := s.loanRepo.Save(loan); err != nil {
		return domain.Loan{}, fmt.Errorf("save loan: %w", err)
	}

	book, err = book.WithStatus(domain.StatusReading)
	if err != nil {
		return domain.Loan{}, fmt.Errorf("book status: %w", err)
	}

	if err := s.bookRepo.Update(bookID, book); err != nil {
		return domain.Loan{}, fmt.Errorf("update book: %w", err)
	}

	return loan, nil
}

func (s *UserService) ReturnBook(userID, bookID string) error {

	loan, err := s.loanRepo.FindByBookIDAndUserID(bookID, userID)

	if err != nil {
		return fmt.Errorf("find loan: %w", err)
	}

	if loan.Status() != domain.LoanStatusBorrowed {
		return domain.ErrLoanNotBorrowed
	}

	loan, err = loan.WithStatus(domain.LoanStatusReturned)
	if err != nil {
		return fmt.Errorf("loan status: %w", err)
	}

	if err := s.loanRepo.Update(loan.BookID(), loan.UserID(), loan); err != nil {
		return fmt.Errorf("update loan: %w", err)
	}

	book, err := s.bookRepo.FindByID(bookID)
	if err != nil {
		return fmt.Errorf("find book: %w", err)
	}

	book, err = book.WithStatus(domain.StatusRead)
	if err != nil {
		return fmt.Errorf("book status: %w", err)
	}

	if err := s.bookRepo.Update(bookID, book); err != nil {
		return fmt.Errorf("update book: %w", err)
	}

	return nil
}

func (s *UserService) ListActiveLoans() ([]domain.Loan, error) {
	loans, err := s.loanRepo.FindAll()

	if err != nil {
		return nil, fmt.Errorf("list loans: %w", err)
	}

	active := make([]domain.Loan, 0, len(loans))

	for _, loan := range loans {
		if loan.Status() == domain.LoanStatusBorrowed {
			active = append(active, loan)
		}
	}

	return active, nil
}

func (s *UserService) RegisterUser(id string) (domain.User, error) {
	user, err := domain.NewUserWithID(id)

	if err != nil {
		return domain.User{}, err
	}

	if _, err := s.userRepo.FindByID(id); err == nil {
		return domain.User{}, domain.ErrUserAlreadyExists
	} else if !errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, fmt.Errorf("find user: %w", err)
	}

	if err := s.userRepo.Save(user); err != nil {
		return domain.User{}, fmt.Errorf("save user: %w", err)
	}
	return user, nil
}
