package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"go-workshop/go_prj/internal/adapter/persistence/sqlite/sqlcgen"
	"go-workshop/go_prj/internal/domain"
)

type LoanBookTx struct {
	db *sql.DB
}

func NewLoanBookTx(db *sql.DB) *LoanBookTx {
	return &LoanBookTx{db: db}
}

func (t *LoanBookTx) BorrowAtomic(loan domain.Loan, book domain.Book) error {
	ctx := context.Background()
	tx, err := t.db.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer tx.Rollback()

	q := sqlcgen.New(t.db).WithTx(tx)

	err = q.CreateLoan(ctx, sqlcgen.CreateLoanParams{
		BookID:     loan.BookID(),
		UserID:     loan.UserID(),
		LoanDate:   loan.LoanDate().Format(timeLayout),
		ReturnDate: loan.ReturnDate().Format(timeLayout),
		Status:     string(domain.LoanStatusBorrowed),
	})

	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrBookAlreadyOnLoan
		}
		return err
	}

	err = q.UpdateBook(ctx, sqlcgen.UpdateBookParams{
		ID:         loan.BookID(),
		Title:      book.Title(),
		AuthorID:   book.Author().ID(),
		AuthorName: book.Author().Name(),
		Status:     string(domain.StatusReading),
		Year:       int64(book.Year()),
		Score:      int64(book.Score()),
	})

	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

func (t *LoanBookTx) ReturnAtomic(loan domain.Loan, book domain.Book) error {
	ctx := context.Background()
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	q := sqlcgen.New(t.db).WithTx(tx)

	err = q.UpdateLoan(ctx, sqlcgen.UpdateLoanParams{
		BookID:     loan.BookID(),
		UserID:     loan.UserID(),
		LoanDate:   loan.LoanDate().Format(timeLayout),
		ReturnDate: loan.ReturnDate().Format(timeLayout),
		Status:     string(loan.Status()),
	})
	if err != nil {
		return err
	}

	err = q.UpdateBook(ctx, sqlcgen.UpdateBookParams{
		ID:         loan.BookID(),
		Title:      book.Title(),
		AuthorID:   book.Author().ID(),
		AuthorName: book.Author().Name(),
		Status:     string(book.Status()),
		Year:       int64(book.Year()),
		Score:      int64(book.Score()),
	})
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
