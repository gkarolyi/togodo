package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gkarolyi/togodo/todotxtlib"
)

var (
	stylePrimary     = lipgloss.NewStyle().Padding(1, 2)
	stylePrimaryBold = stylePrimary.Bold(true)
	styleHelp        = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Italic(true)
)

type model struct {
	choices     []todotxtlib.Todo
	cursor      int
	selected    map[int]struct{}
	store       *todotxtlib.Store
	saveErr     error
	mutationErr error

	filtering bool
	filter    string
	adding    bool
	input     textinput.Model
	setting   bool
}

func initialModel(store *todotxtlib.Store) model {
	input := textinput.New()
	input.Placeholder = "Enter new todo item..."
	input.CharLimit = 150
	input.Width = 50

	choices := store.ListAll()
	return model{
		store:    store,
		choices:  choices,
		selected: make(map[int]struct{}),
		input:    input,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}
