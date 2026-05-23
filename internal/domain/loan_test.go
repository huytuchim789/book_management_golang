package domain

import (
	"testing"
	"time"
)

func TestNewLoanValidation(t *testing.T) {
	tests := []struct {
		name       string
		bookID     string
		userID     string
		loanDate   time.Time
		returnDate time.Time
		wantErr    error
	}{
		{name: "ok", bookID: "1", userID: "1", loanDate: time.Now(), returnDate: time.Now().Add(time.Hour * 24)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewLoan(tt.bookID, tt.userID, tt.loanDate, tt.returnDate)
			if tt.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Fatalf("got err=%v want=%v", err, tt.wantErr)
			}
		})
	}
}

func TestLoanWithBookIDIsolation(t *testing.T) {
	loan, _ := NewLoan("1", "1", time.Now(), time.Now().Add(time.Hour*24))
	updated, err := loan.WithBookID("2")
	if err != nil {
		t.Fatal(err)
	}
	if loan.BookID() != "1" {
		t.Fatal("WithBookID must not mutate original loan")
	}
	if updated.BookID() != "2" {
		t.Fatal("updated book id wrong")
	}
}
