package tui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
	input.SetWidth(50)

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
