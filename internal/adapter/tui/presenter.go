package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"go-workshop/go_prj/internal/domain"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	bookStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 1).
			MarginBottom(1)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)
)

func RenderTitle(text string) string {
	return titleStyle.Render(text)
}

func RenderBooks(books []domain.Book) string {
	if len(books) == 0 {
		return subtitleStyle.Render("No books yet. Use Add book from the menu.")
	}

	lines := make([]string, len(books))
	for i, book := range books {
		lines[i] = bookStyle.Render(formatBook(book))
	}
	return strings.Join(lines, "\n")
}

func RenderError(err error) string {
	if err == nil {
		return ""
	}
	return errorStyle.Render(fmt.Sprintf("Error: %v", err))
}

func RenderHelp(text string) string {
	return helpStyle.Render(text)
}

func formatBook(b domain.Book) string {
	return fmt.Sprintf(
		"%s\n  Author: %s  Year: %d  Score: %d/5  Status: %s",
		b.Title(),
		b.Author().Name(),
		b.Year(),
		b.Score(),
		b.Status(),
	)
}
