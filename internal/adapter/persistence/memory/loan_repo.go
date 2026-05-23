package memory

import (
	"go-workshop/go_prj/internal/domain"
)

type LoanRepo struct {
	loans map[string]domain.Loan
}

func NewLoanRepo() *LoanRepo {
	return &LoanRepo{
		loans: make(map[string]domain.Loan),
	}
}

func loanKey(bookID, userID string) string {
	return bookID + "|" + userID
}

func (r *LoanRepo) Save(loan domain.Loan) error {
	if _, err := r.FindActiveByBookID(loan.BookID()); err == nil {
		return domain.ErrBookAlreadyOnLoan
	} else if err != domain.ErrLoanNotFound {
		return err
	}

	key := loanKey(loan.BookID(), loan.UserID())
	if existing, ok := r.loans[key]; ok && existing.Status() == domain.LoanStatusBorrowed {
		return domain.ErrBookAlreadyOnLoan
	}
	r.loans[key] = loan
	return nil
}

func (r *LoanRepo) FindByBookIDAndUserID(bookID, userID string) (domain.Loan, error) {
	loan, ok := r.loans[loanKey(bookID, userID)]
	if !ok {
		return domain.Loan{}, domain.ErrLoanNotFound
	}
	return loan, nil
}

func (r *LoanRepo) FindActiveByBookID(bookID string) (domain.Loan, error) {
	for _, loan := range r.loans {
		if loan.BookID() == bookID && loan.Status() == domain.LoanStatusBorrowed {
			return loan, nil
		}
	}
	return domain.Loan{}, domain.ErrLoanNotFound
}

func (r *LoanRepo) FindAll() ([]domain.Loan, error) {
	out := make([]domain.Loan, 0, len(r.loans))
	for _, loan := range r.loans {
		out = append(out, loan)
	}
	return out, nil
}

func (r *LoanRepo) Update(bookID, userID string, loan domain.Loan) error {
	key := loanKey(bookID, userID)
	if _, ok := r.loans[key]; !ok {
		return domain.ErrLoanNotFound
	}
	r.loans[key] = loan
	return nil
}

func (r *LoanRepo) Delete(bookID, userID string) error {
	key := loanKey(bookID, userID)
	if _, ok := r.loans[key]; !ok {
		return domain.ErrLoanNotFound
	}
	delete(r.loans, key)
	return nil
}
