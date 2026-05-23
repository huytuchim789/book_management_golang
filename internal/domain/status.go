package domain

type Status string

const (
	StatusRead    Status = "read"
	StatusReading Status = "reading"
	StatusNotRead Status = "not_read"
)

func ParseStatus(s string) (Status, error) {
	switch Status(s) {
	case StatusRead, StatusReading, StatusNotRead:
		return Status(s), nil
	default:
		return "", ErrInvalidStatus
	}
}

type LoanStatus string

const (
	LoanStatusPending  LoanStatus = "pending"
	LoanStatusBorrowed LoanStatus = "borrowed"
	LoanStatusReturned LoanStatus = "returned"
)

func ParseLoanStatus(s string) (LoanStatus, error) {
	switch LoanStatus(s) {
	case LoanStatusPending, LoanStatusBorrowed, LoanStatusReturned:
		return LoanStatus(s), nil
	default:
		return "", ErrInvalidLoanStatus
	}
}
