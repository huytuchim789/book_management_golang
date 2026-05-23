package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"
	"go-workshop/go_prj/internal/domain"
	"go-workshop/go_prj/internal/usecase"
)

type formMode int

const (
	formAdd formMode = iota
	formGet
	formUpdate
	formDelete
	formBorrow
	formReturn
	formRegisterUser
)

type bookForm struct {
	mode    formMode
	inputs  []textinput.Model
	labels  []string
	focus   int
	err     error

	confirmDelete bool
	pendingID     string
}

func newBookForm(mode formMode, sessionUserID string) bookForm {
	f := bookForm{mode: mode}

	switch mode {
	case formAdd:
		f.labels = []string{"Book ID", "Title", "Author name", "Author ID", "Year", "Score (0-5)", "Status"}
		defaults := []string{"", "", "", "1", "2024", "0", "not_read"}
		f.inputs = make([]textinput.Model, len(f.labels))
		for i := range f.inputs {
			f.inputs[i] = newInput(f.labels[i], defaults[i])
		}
	case formUpdate:
		f.labels = []string{"Book ID", "New title (skip if empty)", "New score (skip if empty)", "New status (skip if empty)"}
		f.inputs = make([]textinput.Model, len(f.labels))
		for i := range f.inputs {
			f.inputs[i] = newInput(f.labels[i], "")
		}
	case formBorrow:
		f.labels = []string{"User ID", "Book ID", "Loan days (default 14)"}
		defaults := []string{sessionUserID, "1", "14"}
		f.inputs = make([]textinput.Model, len(f.labels))
		for i := range f.inputs {
			f.inputs[i] = newInput(f.labels[i], defaults[i])
		}
	case formReturn:
		f.labels = []string{"User ID", "Book ID"}
		defaults := []string{sessionUserID, "1"}
		f.inputs = make([]textinput.Model, len(f.labels))
		for i := range f.inputs {
			f.inputs[i] = newInput(f.labels[i], defaults[i])
		}
	case formRegisterUser:
		f.labels = []string{"User ID (unique name)"}
		f.inputs = []textinput.Model{newInput("User ID", "alice")}
	default:
		f.labels = []string{"Book ID"}
		f.inputs = []textinput.Model{newInput("Book ID", "")}
	}

	f.inputs[f.focus].Focus()
	return f
}

func newInput(placeholder, value string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.SetValue(value)
	ti.CharLimit = 120
	ti.Width = 44
	ti.PromptStyle = lipglossPromptStyle()
	ti.TextStyle = lipglossTextStyle()
	return ti
}

func (f *bookForm) Init() tea.Cmd {
	return textinput.Blink
}

func (f *bookForm) Update(msg tea.Msg) (*bookForm, tea.Cmd) {
	if f.confirmDelete {
		return f.updateConfirm(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return f, func() tea.Msg { return backToMenuMsg{} }

		case "tab", "down":
			f.blurFocus()
			f.focus = (f.focus + 1) % len(f.inputs)
			f.focusField()
			return f, textinput.Blink

		case "shift+tab", "up":
			f.blurFocus()
			f.focus = (f.focus - 1 + len(f.inputs)) % len(f.inputs)
			f.focusField()
			return f, textinput.Blink

		case "enter":
			if f.mode == formDelete {
				f.pendingID = strings.TrimSpace(f.inputs[0].Value())
				if f.pendingID == "" {
					f.err = domain.ErrEmptyID
					return f, nil
				}
				f.confirmDelete = true
				f.err = nil
				return f, nil
			}
			if f.focus < len(f.inputs)-1 {
				f.blurFocus()
				f.focus++
				f.focusField()
				return f, textinput.Blink
			}
			return f, submitForm()
		}
	}

	var cmd tea.Cmd
	f.inputs[f.focus], cmd = f.inputs[f.focus].Update(msg)
	return f, cmd
}

func (f *bookForm) updateConfirm(msg tea.Msg) (*bookForm, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return f, nil
	}
	switch strings.ToLower(key.String()) {
	case "y":
		return f, func() tea.Msg { return confirmDeleteMsg(f.pendingID) }
	case "n", "esc":
		f.confirmDelete = false
		f.pendingID = ""
		return f, nil
	}
	return f, nil
}

func (f *bookForm) blurFocus() {
	f.inputs[f.focus].Blur()
}

func (f *bookForm) focusField() {
	f.inputs[f.focus].Focus()
}

func (f *bookForm) View() string {
	if f.confirmDelete {
		body := warnStyle.Render(fmt.Sprintf("Delete book %q permanently?", f.pendingID))
		return RenderPage(f.title(), body, "y confirm · n cancel · esc back")
	}

	var b strings.Builder
	b.WriteString(subtitleStyle.Render("Fields"))
	b.WriteString("\n\n")
	for i, label := range f.labels {
		marker := "  "
		style := subtitleStyle
		if i == f.focus {
			marker = "▸ "
			style = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
		}
		b.WriteString(style.Render(marker+label) + "\n")
		b.WriteString(f.inputs[i].View() + "\n\n")
	}
	if f.err != nil {
		b.WriteString(RenderError(f.err) + "\n")
	}
	hint := formHint(f.mode)
	return RenderPage(f.title(), panelStyle.Render(b.String()), hint)
}

func formHint(mode formMode) string {
	switch mode {
	case formAdd, formUpdate:
		return "tab field · enter submit · esc menu"
	case formBorrow, formReturn:
		return "only books with status read can be borrowed · esc menu"
	default:
		return "enter submit · esc menu"
	}
}

func (f *bookForm) title() string {
	switch f.mode {
	case formAdd:
		return "Add book"
	case formGet:
		return "Book details"
	case formUpdate:
		return "Update book"
	case formDelete:
		return "Delete book"
	case formBorrow:
		return "Borrow book"
	case formReturn:
		return "Return book"
	case formRegisterUser:
		return "Register member"
	default:
		return "Form"
	}
}

type submitFormMsg struct{}
type confirmDeleteMsg string
type backToMenuMsg struct{}

func submitForm() tea.Cmd {
	return func() tea.Msg { return submitFormMsg{} }
}

func (m *model) handleFormSubmit() (tea.Model, tea.Cmd) {
	if m.form == nil {
		return m, nil
	}

	f := m.form

	switch f.mode {
	case formAdd:
		book, err := parseAndCreate(m.books, f.inputs)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.resetToResult("Book added", RenderSuccess(fmt.Sprintf("Saved %q", book.Title()))+"\n\n"+RenderBookDetail(book))
		return m, nil

	case formGet:
		id := strings.TrimSpace(f.inputs[0].Value())
		book, err := m.books.Get(id)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.resetToResult("Book details", RenderBookDetail(book))
		return m, nil

	case formUpdate:
		book, err := parseAndUpdate(m.books, f.inputs)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.resetToResult("Book updated", RenderBookDetail(book))
		return m, nil

	case formBorrow:
		userID := strings.TrimSpace(f.inputs[0].Value())
		bookID := strings.TrimSpace(f.inputs[1].Value())
		daysStr := strings.TrimSpace(f.inputs[2].Value())
		if daysStr == "" {
			daysStr = "14"
		}
		days, err := strconv.Atoi(daysStr)
		if err != nil || days < 1 {
			f.err = fmt.Errorf("loan days: enter a positive number")
			return m, nil
		}
		due := time.Now().AddDate(0, 0, days)
		loan, err := m.users.BorrowBook(userID, bookID, due)
		if err != nil {
			f.err = err
			return m, nil
		}
		title, _ := m.books.Get(bookID)
		m.resetToResult("Loan created", RenderLoanDetail(loan, title.Title()))
		return m, nil

	case formReturn:
		userID := strings.TrimSpace(f.inputs[0].Value())
		bookID := strings.TrimSpace(f.inputs[1].Value())
		if err := m.users.ReturnBook(userID, bookID); err != nil {
			f.err = err
			return m, nil
		}
		book, _ := m.books.Get(bookID)
		m.resetToResult("Book returned", RenderSuccess(fmt.Sprintf("%q returned by %s", book.Title(), userID))+"\n\n"+RenderBookDetail(book))
		return m, nil

	case formRegisterUser:
		id := strings.TrimSpace(f.inputs[0].Value())
		user, err := m.users.RegisterUser(id)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.resetToResult("Member registered", RenderSuccess(fmt.Sprintf("User %q ready to borrow", user.UUID())))
		return m, nil
	}

	return m, nil
}

func (m *model) resetToResult(title, content string) {
	m.form = nil
	m.screen = screenResult
	m.resultTitle = title
	m.content = content
	m.err = nil
}

func (m *model) handleDeleteConfirm(id string) (tea.Model, tea.Cmd) {
	err := m.books.Delete(id)
	m.form = nil
	m.screen = screenResult
	m.resultTitle = "Delete book"
	if err != nil {
		m.err = err
		m.content = ""
	} else {
		m.err = nil
		m.content = RenderSuccess(fmt.Sprintf("Deleted book %q", id))
	}
	return m, nil
}

func parseAndCreate(svc *usecase.BookService, inputs []textinput.Model) (domain.Book, error) {
	id := strings.TrimSpace(inputs[0].Value())
	title := strings.TrimSpace(inputs[1].Value())
	authorName := strings.TrimSpace(inputs[2].Value())
	authorID := strings.TrimSpace(inputs[3].Value())
	if authorID == "" {
		authorID = "1"
	}

	year, err := strconv.Atoi(strings.TrimSpace(inputs[4].Value()))
	if err != nil {
		return domain.Book{}, fmt.Errorf("year must be a number")
	}

	score, err := strconv.Atoi(strings.TrimSpace(inputs[5].Value()))
	if err != nil {
		return domain.Book{}, fmt.Errorf("score must be a number")
	}

	status, err := domain.ParseStatus(strings.TrimSpace(inputs[6].Value()))
	if err != nil {
		return domain.Book{}, err
	}

	return svc.Create(usecase.CreateBookInput{
		ID: id, Title: title, AuthorID: authorID, AuthorName: authorName,
		Status: status, Year: year, Score: score,
	})
}

func parseAndUpdate(svc *usecase.BookService, inputs []textinput.Model) (domain.Book, error) {
	id := strings.TrimSpace(inputs[0].Value())
	in := usecase.UpdateBookInput{ID: id}

	if t := strings.TrimSpace(inputs[1].Value()); t != "" {
		in.Title = &t
	}
	if s := strings.TrimSpace(inputs[2].Value()); s != "" {
		score, err := strconv.Atoi(s)
		if err != nil {
			return domain.Book{}, fmt.Errorf("score must be a number")
		}
		in.Score = &score
	}
	if st := strings.TrimSpace(inputs[3].Value()); st != "" {
		status, err := domain.ParseStatus(st)
		if err != nil {
			return domain.Book{}, err
		}
		in.Status = &status
	}

	return svc.Update(in)
}

func lipglossPromptStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
}

func lipglossTextStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
}
