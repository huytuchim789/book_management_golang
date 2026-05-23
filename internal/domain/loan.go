package domain

import "time"

type Loan struct {
	bookID     string
	userID     string
	loanDate   time.Time
	returnDate time.Time
	status     LoanStatus
}

func NewLoan(bookID, userID string, loanDate, returnDate time.Time) (Loan, error) {
	if bookID == "" {
		return Loan{}, ErrEmptyBookID
	}
	if userID == "" {
		return Loan{}, ErrEmptyUserID
	}
	if loanDate.After(returnDate) {
		return Loan{}, ErrInvalidLoanDate
	}
	return Loan{
		bookID:     bookID,
		userID:     userID,
		loanDate:   loanDate,
		returnDate: returnDate,
	}, nil
}

func (l Loan) BookID() string {
	return l.bookID
}

func (l Loan) UserID() string {
	return l.userID
}

func (l Loan) LoanDate() time.Time {
	return l.loanDate
}

func (l Loan) ReturnDate() time.Time {
	return l.returnDate
}

func (l Loan) WithBookID(bookID string) (Loan, error) {
	if bookID == "" {
		return Loan{}, ErrEmptyBookID
	}
	return Loan{
		bookID:     bookID,
		userID:     l.userID,
		loanDate:   l.loanDate,
		returnDate: l.returnDate,
		status:     l.status,
	}, nil
}

func (l Loan) WithUserID(userID string) (Loan, error) {
	if userID == "" {
		return Loan{}, ErrEmptyUserID
	}
	return Loan{
		bookID:     l.bookID,
		userID:     userID,
		loanDate:   l.loanDate,
		returnDate: l.returnDate,
		status:     l.status,
	}, nil
}

func (l Loan) WithStatus(status LoanStatus) (Loan, error) {
	if _, err := ParseLoanStatus(string(status)); err != nil {
		return Loan{}, err
	}
	return Loan{
		bookID:     l.bookID,
		userID:     l.userID,
		loanDate:   l.loanDate,
		returnDate: l.returnDate,
		status:     status,
	}, nil
}

func (l Loan) WithReturnDate(returnDate time.Time) (Loan, error) {
	if returnDate.Before(l.loanDate) {
		return Loan{}, ErrInvalidReturnDate
	}
	return Loan{
		bookID:     l.bookID,
		userID:     l.userID,
		loanDate:   l.loanDate,
		returnDate: returnDate,
		status:     l.status,
	}, nil
}

func (l Loan) Status() LoanStatus {
	return l.status
}
