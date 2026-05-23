package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"go-workshop/go_prj/internal/usecase"
)

type screen int

const (
	screenMenu screen = iota
	screenList
	screenForm
	screenResult
)

type menuItem struct {
	title, desc string
	action      menuAction
}

type menuAction int

const (
	actionList menuAction = iota
	actionAdd
	actionGet
	actionUpdate
	actionDelete
	actionQuit
)

func (i menuItem) Title() string       { return i.title }
func (i menuItem) Description() string { return i.desc }
func (i menuItem) FilterValue() string { return i.title }

type model struct {
	books       *usecase.BookService
	screen      screen
	menu        list.Model
	form        *bookForm
	content     string
	resultTitle string
	err         error
}

func newModel(books *usecase.BookService) model {
	items := []list.Item{
		menuItem{title: "List books", desc: "Show all books", action: actionList},
		menuItem{title: "Add book", desc: "Create a new book", action: actionAdd},
		menuItem{title: "Get book", desc: "Find by ID", action: actionGet},
		menuItem{title: "Update book", desc: "Change title, score, or status", action: actionUpdate},
		menuItem{title: "Delete book", desc: "Remove by ID", action: actionDelete},
		menuItem{title: "Quit", desc: "Exit BookHub", action: actionQuit},
	}

	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = true

	l := list.New(items, delegate, 0, 0)
	l.Title = "BookHub"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	return model{
		books:  books,
		screen: screenMenu,
		menu:   l,
	}
}

func Run(books *usecase.BookService) error {
	m := newModel(books)
	p := tea.NewProgram(&m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.menu.SetWidth(msg.Width)
		m.menu.SetHeight(msg.Height - 4)
		return m, nil

	case backToMenuMsg:
		m.screen = screenMenu
		m.form = nil
		m.content = ""
		m.err = nil
		return m, nil

	case submitFormMsg:
		return m.handleFormSubmit()

	case confirmDeleteMsg:
		return m.handleDeleteConfirm(string(msg))
	}

	switch m.screen {
	case screenMenu:
		return m.updateMenu(msg)
	case screenList, screenResult:
		return m.updateBackScreen(msg)
	case screenForm:
		return m.updateForm(msg)
	}

	return m, nil
}

func (m *model) updateBackScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc", "b", "q", "enter":
			m.screen = screenMenu
			m.content = ""
			m.err = nil
			return m, nil
		}
	}
	return m, nil
}

func (m *model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.form == nil {
		return m, nil
	}

	updated, cmd := m.form.Update(msg)
	m.form = updated
	return m, cmd
}

func (m *model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "ctrl+c" {
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.menu, cmd = m.menu.Update(msg)

	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "enter" {
		item, ok := m.menu.SelectedItem().(menuItem)
		if !ok {
			return m, cmd
		}

		switch item.action {
		case actionList:
			books, err := m.books.List()
			if err != nil {
				m.err = err
			} else {
				m.content = RenderBooks(books)
				m.err = nil
			}
			m.screen = screenList
			m.resultTitle = "Your Library"

		case actionAdd:
			f := newBookForm(formAdd)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionGet:
			f := newBookForm(formGet)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionUpdate:
			f := newBookForm(formUpdate)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionDelete:
			f := newBookForm(formDelete)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionQuit:
			return m, tea.Quit
		}
	}

	return m, cmd
}

func (m *model) View() string {
	switch m.screen {
	case screenForm:
		if m.form != nil {
			return m.form.View()
		}
		return ""

	case screenList, screenResult:
		var b strings.Builder
		title := m.resultTitle
		if title == "" {
			title = "Result"
		}
		b.WriteString(RenderTitle(title))
		b.WriteString("\n")
		if m.err != nil {
			b.WriteString(RenderError(m.err))
			b.WriteString("\n")
		} else {
			b.WriteString(m.content)
			b.WriteString("\n")
		}
		b.WriteString(RenderHelp("esc / b / enter — back to menu"))
		return b.String()

	default:
		return fmt.Sprintf("%s\n%s", RenderTitle("Welcome to BookHub"), m.menu.View())
	}
}
