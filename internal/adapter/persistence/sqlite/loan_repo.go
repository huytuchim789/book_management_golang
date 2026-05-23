package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go-workshop/go_prj/internal/adapter/persistence/sqlite/sqlcgen"
	"go-workshop/go_prj/internal/domain"
)

const timeLayout = time.RFC3339

type LoanRepo struct {
	q *sqlcgen.Queries
}

func NewLoanRepo(db *sql.DB) *LoanRepo {
	return &LoanRepo{q: sqlcgen.New(db)}
}

func (r *LoanRepo) Save(loan domain.Loan) error {
	if _, err := r.FindActiveByBookID(loan.BookID()); err == nil {
		return domain.ErrBookAlreadyOnLoan
	} else if !errors.Is(err, domain.ErrLoanNotFound) {
		return err
	}

	existing, err := r.FindByBookIDAndUserID(loan.BookID(), loan.UserID())
	if err == nil {
		if existing.Status() == domain.LoanStatusBorrowed {
			return domain.ErrBookAlreadyOnLoan
		}
		return r.Update(loan.BookID(), loan.UserID(), loan)
	}
	if !errors.Is(err, domain.ErrLoanNotFound) {
		return err
	}

	err = r.q.CreateLoan(context.Background(), sqlcgen.CreateLoanParams{
		BookID:     loan.BookID(),
		UserID:     loan.UserID(),
		LoanDate:   loan.LoanDate().Format(timeLayout),
		ReturnDate: loan.ReturnDate().Format(timeLayout),
		Status:     string(loan.Status()),
	})
	if isUniqueViolation(err) {
		return domain.ErrBookAlreadyOnLoan
	}
	return err
}

func (r *LoanRepo) FindByBookIDAndUserID(bookID, userID string) (domain.Loan, error) {
	row, err := r.q.GetLoan(context.Background(), sqlcgen.GetLoanParams{
		BookID: bookID,
		UserID: userID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Loan{}, domain.ErrLoanNotFound
	}
	if err != nil {
		return domain.Loan{}, err
	}
	return toDomainLoan(row)
}

func (r *LoanRepo) FindActiveByBookID(bookID string) (domain.Loan, error) {
	row, err := r.q.GetActiveLoanByBookID(context.Background(), bookID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Loan{}, domain.ErrLoanNotFound
	}
	if err != nil {
		return domain.Loan{}, err
	}
	return toDomainLoan(row)
}

func (r *LoanRepo) FindAll() ([]domain.Loan, error) {
	rows, err := r.q.ListLoans(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]domain.Loan, 0, len(rows))
	for _, row := range rows {
		loan, err := toDomainLoan(row)
		if err != nil {
			return nil, err
		}
		out = append(out, loan)
	}
	return out, nil
}

func (r *LoanRepo) Update(bookID, userID string, loan domain.Loan) error {
	if _, err := r.FindByBookIDAndUserID(bookID, userID); err != nil {
		return err
	}
	return r.q.UpdateLoan(context.Background(), sqlcgen.UpdateLoanParams{
		BookID:     bookID,
		UserID:     userID,
		LoanDate:   loan.LoanDate().Format(timeLayout),
		ReturnDate: loan.ReturnDate().Format(timeLayout),
		Status:     string(loan.Status()),
	})
}

func (r *LoanRepo) Delete(bookID, userID string) error {
	if _, err := r.FindByBookIDAndUserID(bookID, userID); err != nil {
		return err
	}
	return r.q.DeleteLoan(context.Background(), sqlcgen.DeleteLoanParams{
		BookID: bookID,
		UserID: userID,
	})
}

func toDomainLoan(row sqlcgen.Loan) (domain.Loan, error) {
	loanDate, err := time.Parse(timeLayout, row.LoanDate)
	if err != nil {
		return domain.Loan{}, err
	}
	returnDate, err := time.Parse(timeLayout, row.ReturnDate)
	if err != nil {
		return domain.Loan{}, err
	}
	loan, err := domain.NewLoan(row.BookID, row.UserID, loanDate, returnDate)
	if err != nil {
		return domain.Loan{}, err
	}
	status, err := domain.ParseLoanStatus(row.Status)
	if err != nil {
		return domain.Loan{}, err
	}
	return loan.WithStatus(status)
}
