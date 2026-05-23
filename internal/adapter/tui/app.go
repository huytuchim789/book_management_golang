package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"
	"go-workshop/go_prj/internal/usecase"
)

type screen int

const (
	screenMenu screen = iota
	screenList
	screenForm
	screenResult
	screenLoans
)

type menuItem struct {
	title, desc string
	action      menuAction
}

type menuAction int

const (
	actionBrowse menuAction = iota
	actionAdd
	actionGet
	actionUpdate
	actionDelete
	actionBorrow
	actionReturn
	actionLoans
	actionRegisterUser
	actionQuit
)

func (i menuItem) Title() string       { return i.title }
func (i menuItem) Description() string { return i.desc }
func (i menuItem) FilterValue() string { return i.title }

type model struct {
	books         *usecase.BookService
	users         *usecase.UserService
	sessionUserID string
	screen        screen
	menu        list.Model
	form        *bookForm
	content     string
	resultTitle string
	err         error
	width       int
	height      int
}

func newModel(books *usecase.BookService, users *usecase.UserService, sessionUserID string) model {
	items := []list.Item{
		menuItem{title: "Browse library", desc: "Table of all books", action: actionBrowse},
		menuItem{title: "Add book", desc: "Register a new book", action: actionAdd},
		menuItem{title: "View book", desc: "Lookup by ID", action: actionGet},
		menuItem{title: "Update book", desc: "Edit title, score, or status", action: actionUpdate},
		menuItem{title: "Delete book", desc: "Remove from library", action: actionDelete},
		menuItem{title: "Active loans", desc: "Books currently borrowed", action: actionLoans},
		menuItem{title: "Borrow book", desc: "Lend to a member (read → reading)", action: actionBorrow},
		menuItem{title: "Return book", desc: "Mark loan as returned", action: actionReturn},
		menuItem{title: "Register member", desc: "Create borrower ID", action: actionRegisterUser},
		menuItem{title: "Quit", desc: "Exit BookHub", action: actionQuit},
	}

	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = true
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipglossAccent())
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("241"))

	l := list.New(items, delegate, 0, 0)
	l.Title = "Main menu"
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("205")).Bold(true)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	return model{
		books:         books,
		users:         users,
		sessionUserID: sessionUserID,
		screen:        screenMenu,
		menu:          l,
	}
}

func Run(books *usecase.BookService, users *usecase.UserService, sessionUserID string) error {
	m := newModel(books, users, sessionUserID)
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
		m.width = msg.Width
		m.height = msg.Height
		m.menu.SetWidth(msg.Width - 4)
		m.menu.SetHeight(min(msg.Height-12, 14))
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
	case screenList, screenResult, screenLoans:
		return m.updateBackScreen(msg)
	case screenForm:
		return m.updateForm(msg)
	}

	return m, nil
}

func (m *model) updateBackScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc", "b", "enter", "q":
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
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.menu, cmd = m.menu.Update(msg)

	if key, ok := msg.(tea.KeyMsg); ok && key.String() == "enter" {
		item, ok := m.menu.SelectedItem().(menuItem)
		if !ok {
			return m, cmd
		}

		switch item.action {
		case actionBrowse:
			books, err := m.books.List()
			if err != nil {
				m.err = err
			} else {
				m.content = RenderBooksTable(books)
				m.err = nil
			}
			m.screen = screenList
			m.resultTitle = "Library"

		case actionLoans:
			loans, err := m.users.ListActiveLoans()
			if err != nil {
				m.err = err
			} else {
				m.content = RenderLoansTable(loans, m.bookTitle)
				m.err = nil
			}
			m.screen = screenLoans
			m.resultTitle = "Active loans"

		case actionAdd:
			f := newBookForm(formAdd, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionGet:
			f := newBookForm(formGet, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionUpdate:
			f := newBookForm(formUpdate, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionDelete:
			f := newBookForm(formDelete, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionBorrow:
			f := newBookForm(formBorrow, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionReturn:
			f := newBookForm(formReturn, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionRegisterUser:
			f := newBookForm(formRegisterUser, m.sessionUserID)
			m.form = &f
			m.screen = screenForm
			return m, f.Init()

		case actionQuit:
			return m, tea.Quit
		}
	}

	return m, cmd
}

func (m *model) bookTitle(id string) string {
	book, err := m.books.Get(id)
	if err != nil {
		return "?"
	}
	return book.Title()
}

func (m *model) statsLine() string {
	books, err := m.books.List()
	if err != nil {
		return ""
	}
	loans, err := m.users.ListActiveLoans()
	if err != nil {
		return RenderStats(len(books), 0)
	}
	return RenderStats(len(books), len(loans))
}

func (m *model) View() string {
	switch m.screen {
	case screenForm:
		if m.form != nil {
			return m.form.View()
		}
		return ""

	case screenList, screenLoans, screenResult:
		title := m.resultTitle
		if title == "" {
			title = "Result"
		}
		body := m.content
		if m.err != nil {
			body = RenderError(m.err)
		}
		return RenderPage(title, body, "esc · enter · b — back to menu")

	default:
		menuBody := RenderSessionUser(m.sessionUserID) + "\n" + m.statsLine() + "\n\n" + m.menu.View()
		return RenderPage("Welcome", menuBody, "↑↓ navigate · enter select · q quit")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func lipglossAccent() lipgloss.Color {
	return lipgloss.Color("205")
}
