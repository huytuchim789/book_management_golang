package cli

import (
	"fmt"
	"strings"

	"go-workshop/go_prj/internal/domain"
)

func FormatBook(b domain.Book) string {
	return fmt.Sprintf(
		"ID: %s | Title: %s | Author: %s | Year: %d | Score: %d | Status: %s",
		b.ID(), b.Title(), b.Author().Name(), b.Year(), b.Score(), b.Status(),
	)
}

func FormatBooks(books []domain.Book) string {
	if len(books) == 0 {
		return "No books."
	}
	lines := make([]string, len(books))
	for i, book := range books {
		lines[i] = FormatBook(book)
	}
	return strings.Join(lines, "\n")
}
