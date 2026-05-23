package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"go-workshop/go_prj/internal/domain"
)

var (
	appStyle = lipgloss.NewStyle().Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("57")).
			Padding(0, 2).
			Width(72)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Bold(true)

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("238")).
			MarginTop(1)

	statStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))
)

func RenderHeader() string {
	return headerStyle.Render(" BookHub · Library & Loans ")
}

func RenderFooter(keys string) string {
	return helpStyle.Render(keys)
}

func RenderPage(title, body, footer string) string {
	var parts []string
	parts = append(parts, RenderHeader(), "")
	if title != "" {
		parts = append(parts, titleStyle.Render(title), "")
	}
	if body != "" {
		parts = append(parts, body)
	}
	if footer != "" {
		parts = append(parts, RenderFooter(footer))
	}
	return appStyle.Render(strings.Join(parts, "\n"))
}

func RenderStats(bookCount, loanCount int) string {
	return statStyle.Render(fmt.Sprintf("%d books in library  ·  %d active loans", bookCount, loanCount))
}

func RenderSessionUser(id string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("117")).
		Render("Session user ID: " + id)
}

func RenderTitle(text string) string {
	return titleStyle.Render(text)
}

func RenderError(err error) string {
	if err == nil {
		return ""
	}
	return errorStyle.Render("✗ " + err.Error())
}

func RenderSuccess(msg string) string {
	return successStyle.Render("✓ " + msg)
}

func RenderHelp(text string) string {
	return helpStyle.Render(text)
}

func StatusBadge(status domain.Status) string {
	switch status {
	case domain.StatusRead:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render("read")
	case domain.StatusReading:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("reading")
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render("not_read")
	}
}

func LoanBadge(status domain.LoanStatus) string {
	switch status {
	case domain.LoanStatusBorrowed:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("borrowed")
	case domain.LoanStatusReturned:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render("returned")
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(string(status))
	}
}

func RenderBooksTable(books []domain.Book) string {
	if len(books) == 0 {
		return subtitleStyle.Render("No books yet — add one from the menu.")
	}

	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	row := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	var b strings.Builder
	b.WriteString(header.Render(tableRow(
		padCell("ID", 6),
		padCell("TITLE", 28),
		padCell("AUTHOR", 18),
		padCell("STATUS", 10),
		padCellRight("SCORE", 5),
	)))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render(strings.Repeat("─", 72)))
	b.WriteString("\n")

	for _, book := range books {
		title := truncate(book.Title(), 28)
		author := truncate(book.Author().Name(), 18)
		b.WriteString(row.Render(tableRow(
			padCell(book.ID(), 6),
			padCell(title, 28),
			padCell(author, 18),
			padCell(StatusBadge(book.Status()), 10),
			padCellRight(fmt.Sprintf("%d", book.Score()), 5),
		)))
		b.WriteString("\n")
	}
	return panelStyle.Render(b.String())
}

func RenderBookDetail(book domain.Book) string {
	body := fmt.Sprintf(
		"ID: %s\nTitle: %s\nAuthor: %s\nYear: %d\nScore: %d/5\nStatus: %s",
		book.ID(),
		book.Title(),
		book.Author().Name(),
		book.Year(),
		book.Score(),
		StatusBadge(book.Status()),
	)
	return panelStyle.Render(body)
}

func RenderLoansTable(loans []domain.Loan, bookTitle func(string) string) string {
	if len(loans) == 0 {
		return subtitleStyle.Render("No active loans.")
	}

	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	row := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	var b strings.Builder
	b.WriteString(header.Render(tableRow(
		padCell("BOOK", 6),
		padCell("TITLE", 24),
		padCell("USER", 12),
		padCell("DUE", 12),
		padCell("STATUS", 8),
	)))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render(strings.Repeat("─", 72)))
	b.WriteString("\n")

	for _, loan := range loans {
		title := truncate(bookTitle(loan.BookID()), 24)
		due := loan.ReturnDate().Format("2006-01-02")
		if time.Now().After(loan.ReturnDate()) && loan.Status() == domain.LoanStatusBorrowed {
			due = warnStyle.Render(due + " !")
		}
		b.WriteString(row.Render(tableRow(
			padCell(loan.BookID(), 6),
			padCell(title, 24),
			padCell(truncate(loan.UserID(), 12), 12),
			padCell(due, 12),
			padCell(LoanBadge(loan.Status()), 8),
		)))
		b.WriteString("\n")
	}
	return panelStyle.Render(b.String())
}

func RenderLoanDetail(loan domain.Loan, bookTitle string) string {
	body := fmt.Sprintf(
		"Book: %s (%s)\nBorrower: %s\nLoan date: %s\nDue date: %s\nStatus: %s",
		loan.BookID(),
		bookTitle,
		loan.UserID(),
		loan.LoanDate().Format("2006-01-02 15:04"),
		loan.ReturnDate().Format("2006-01-02 15:04"),
		LoanBadge(loan.Status()),
	)
	return panelStyle.Render(body)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func tableRow(cells ...string) string {
	return strings.Join(cells, " ")
}

func padCell(s string, width int) string {
	if w := lipgloss.Width(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func padCellRight(s string, width int) string {
	if w := lipgloss.Width(s); w < width {
		return strings.Repeat(" ", width-w) + s
	}
	return s
}
