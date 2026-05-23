package domain

import "errors"

var (
	ErrEmptyID           = errors.New("id is required")
	ErrEmptyTitle        = errors.New("title is required")
	ErrEmptyAuthorName   = errors.New("author name is required")
	ErrInvalidScore      = errors.New("score must be between 0 and 5")
	ErrInvalidStatus     = errors.New("invalid status")
	ErrBookNotFound      = errors.New("book not found")
	ErrBookAlreadyExists = errors.New("book already exists")

	// Loan errors
	ErrEmptyBookID     = errors.New("book id is required")
	ErrEmptyUserID     = errors.New("user id is required")
	ErrInvalidLoanDate = errors.New("loan date must be before return date")

	// User errors
	ErrEmptyUUID         = errors.New("uuid is required")
	ErrInvalidReturnDate = errors.New("return date must be in the future")
	ErrBookNotLendable   = errors.New("book is not lendable")
	ErrInvalidLoanStatus = errors.New("invalid loan status")
	ErrUserNotFound      = errors.New("user not found")
	ErrLoanNotFound      = errors.New("loan not found")
	ErrLoanNotBorrowed   = errors.New("loan is not borrowed")
	ErrBookAlreadyOnLoan = errors.New("book already on loan")
	ErrUserAlreadyExists = errors.New("user already exists")
)
