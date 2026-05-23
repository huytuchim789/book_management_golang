package usecase

import (
	"go-workshop/go_prj/internal/domain"
	"time"
)

type CreateLoanInput struct {
	BookID     string
	UserID     string
	LoanDate   time.Time
	ReturnDate time.Time
}

type UpdateLoanInput struct {
	BookID     string
	UserID     string
	LoanDate   time.Time
	ReturnDate time.Time
}

type LoanService struct {
	repo LoanRepository
}

func NewLoanService(repo LoanRepository) *LoanService {
	return &LoanService{repo: repo}
}

func (s *LoanService) Create(input CreateLoanInput) (domain.Loan, error) {
	loan, err := domain.NewLoan(input.BookID, input.UserID, input.LoanDate, input.ReturnDate)
	if err != nil {
		return domain.Loan{}, err
	}
	if err := s.repo.Save(loan); err != nil {
		return domain.Loan{}, err
	}
	return domain.Loan{}, nil
}
func (s *LoanService) Update(input UpdateLoanInput) (domain.Loan, error) {
	loan, err := s.repo.FindByBookIDAndUserID(input.BookID, input.UserID)
	if err != nil {
		return domain.Loan{}, err
	}
	loan, err = loan.WithBookID(input.BookID)
	if err != nil {
		return domain.Loan{}, err
	}
	loan, err = loan.WithUserID(input.UserID)
	return domain.Loan{}, nil
}
func (s *LoanService) Get(bookID, userID string) (domain.Loan, error) {
	loan, err := s.repo.FindByBookIDAndUserID(bookID, userID)
	if err != nil {
		return domain.Loan{}, err
	}
	return loan, nil
}
func (s *LoanService) GetAll() ([]domain.Loan, error) {
	loans, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return loans, nil
}
func (s *LoanService) Delete(bookID, userID string) error {
	err := s.repo.Delete(bookID, userID)
	if err != nil {
		return err
	}
	return nil
}
