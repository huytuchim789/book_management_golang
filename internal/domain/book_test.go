package domain

import "testing"

func TestNewBookValidation(t *testing.T) {
	author, _ := NewAuthor("1", "Author")

	tests := []struct {
		name    string
		id      string
		title   string
		score   int
		wantErr error
	}{
		{name: "ok", id: "1", title: "Book", score: 3},
		{name: "empty id", id: "", title: "Book", score: 3, wantErr: ErrEmptyID},
		{name: "empty title", id: "1", title: "", score: 3, wantErr: ErrEmptyTitle},
		{name: "score too high", id: "1", title: "Book", score: 6, wantErr: ErrInvalidScore},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBook(tt.id, tt.title, StatusRead, author, 2020, tt.score)
			if tt.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Fatalf("got err=%v want=%v", err, tt.wantErr)
			}
		})
	}
}

func TestBookWithTitleIsolation(t *testing.T) {
	author, _ := NewAuthor("1", "Author")
	book, _ := NewBook("1", "Original", StatusRead, author, 2020, 4)

	updated, err := book.WithTitle("Updated")
	if err != nil {
		t.Fatal(err)
	}
	if book.Title() != "Original" {
		t.Fatal("WithTitle must not mutate original book")
	}
	if updated.Title() != "Updated" {
		t.Fatal("updated title wrong")
	}
}
