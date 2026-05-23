package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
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
)

type bookForm struct {
	mode    formMode
	inputs  []textinput.Model
	labels  []string
	focus   int
	err     error
	message string

	confirmDelete bool
	pendingID     string
}

func newBookForm(mode formMode) bookForm {
	f := bookForm{mode: mode}

	switch mode {
	case formAdd:
		f.labels = []string{"ID", "Title", "Author", "Author ID", "Year", "Score (0-5)", "Status (read/reading/not_read)"}
		defaults := []string{"", "", "", "1", "2024", "0", "not_read"}
		f.inputs = make([]textinput.Model, len(f.labels))
		for i := range f.inputs {
			f.inputs[i] = newInput(f.labels[i], defaults[i])
		}
	case formUpdate:
		f.labels = []string{"ID", "New title (empty=skip)", "New score (empty=skip)", "New status (empty=skip)"}
		f.inputs = make([]textinput.Model, len(f.labels))
		for i := range f.inputs {
			f.inputs[i] = newInput(f.labels[i], "")
		}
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
	ti.Width = 40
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
			if f.confirmDelete {
				f.confirmDelete = false
				f.pendingID = ""
				return f, nil
			}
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
	var b strings.Builder
	b.WriteString(RenderTitle(f.title()))

	if f.confirmDelete {
		b.WriteString("\n")
		b.WriteString(warnStyle.Render(fmt.Sprintf("Delete book %q?", f.pendingID)))
		b.WriteString("\n")
		b.WriteString(RenderHelp("y confirm · n cancel"))
		return b.String()
	}

	b.WriteString("\n")
	for i, label := range f.labels {
		marker := "  "
		if i == f.focus {
			marker = "> "
		}
		b.WriteString(subtitleStyle.Render(marker+label) + "\n")
		b.WriteString(f.inputs[i].View() + "\n\n")
	}

	if f.err != nil {
		b.WriteString(RenderError(f.err) + "\n")
	}
	if f.message != "" {
		b.WriteString(successStyle.Render(f.message) + "\n")
	}
	b.WriteString(RenderHelp("tab/next field · enter submit · esc back"))
	return b.String()
}

func (f *bookForm) title() string {
	switch f.mode {
	case formAdd:
		return "Add Book"
	case formGet:
		return "Get Book"
	case formUpdate:
		return "Update Book"
	case formDelete:
		return "Delete Book"
	default:
		return "Form"
	}
}

// --- tea messages for async submit ---

type submitFormMsg struct{}
type confirmDeleteMsg string
type formDoneMsg struct {
	message string
	err     error
	book    *domain.Book
}

func submitForm() tea.Cmd {
	return func() tea.Msg { return submitFormMsg{} }
}

type backToMenuMsg struct{}

func (m *model) handleFormSubmit() (tea.Model, tea.Cmd) {
	if m.form == nil {
		return m, nil
	}

	svc := m.books
	f := m.form

	switch f.mode {
	case formAdd:
		book, err := parseAndCreate(svc, f.inputs)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.form = nil
		m.screen = screenResult
		m.content = RenderBooks([]domain.Book{book})
		m.err = nil
		m.resultTitle = "Book Created"
		return m, nil

	case formGet:
		id := strings.TrimSpace(f.inputs[0].Value())
		book, err := svc.Get(id)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.form = nil
		m.screen = screenResult
		m.content = RenderBooks([]domain.Book{book})
		m.resultTitle = "Book Details"
		m.err = nil
		return m, nil

	case formUpdate:
		book, err := parseAndUpdate(svc, f.inputs)
		if err != nil {
			f.err = err
			return m, nil
		}
		m.form = nil
		m.screen = screenResult
		m.content = RenderBooks([]domain.Book{book})
		m.resultTitle = "Book Updated"
		m.err = nil
		return m, nil
	}

	return m, nil
}

func (m *model) handleDeleteConfirm(id string) (tea.Model, tea.Cmd) {
	err := m.books.Delete(id)
	m.form = nil
	m.screen = screenResult
	m.resultTitle = "Delete Book"
	if err != nil {
		m.err = err
		m.content = ""
	} else {
		m.err = nil
		m.content = successStyle.Render(fmt.Sprintf("Deleted book %q.", id))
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
		return domain.Book{}, fmt.Errorf("year: invalid number")
	}

	score, err := strconv.Atoi(strings.TrimSpace(inputs[5].Value()))
	if err != nil {
		return domain.Book{}, fmt.Errorf("score: invalid number")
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
			return domain.Book{}, fmt.Errorf("score: invalid number")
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
