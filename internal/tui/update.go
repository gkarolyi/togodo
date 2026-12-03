package tui

import (
	"fmt"
	"os"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

// Run starts the TUI interface
func Run(service *todotxtlib.Service) error {
	var options []tea.ProgramOption
	if term.IsTerminal(os.Stdin.Fd()) {
		options = append(options, tea.WithInput(os.Stdin))
	}
	_, err := newProgram(service, options...).Run()
	return err
}

func newProgram(service *todotxtlib.Service, options ...tea.ProgramOption) *tea.Program {
	return tea.NewProgram(initialModel(service), options...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case fileChecked:
		m.fileErr = msg.err
		if msg.err == nil && m.service.ApplyFileUpdate(msg.update) {
			m.refreshFilter()
		}
		return m, m.checkFile()
	case tea.KeyPressMsg:
		key := msg.String()
		if msg.Code == tea.KeySpace && msg.Mod == 0 {
			key = " "
		}
		// If we're setting priority, handle priority keys
		if m.setting {
			if key == "esc" {
				m.setting = false
				return m, nil
			}
			if key == "0" || (len(key) == 1 && (key[0] >= 'a' && key[0] <= 'z' || key[0] >= 'A' && key[0] <= 'Z')) {
				priority := key
				if key == "0" {
					priority = ""
				}
				m.updateSelected("set priority", func(indices []int) ([]todotxtlib.Todo, error) {
					return m.service.SetPriorities(indices, priority)
				})
				m.setting = false
			}
			return m, nil
		}

		// If we're adding, handle all keys through the text input except ESC and Enter
		if m.adding {
			switch msg.Code {
			case tea.KeyEsc:
				m.adding = false
				m.input.Reset()
				m.input.Blur()
				return m, nil
			case tea.KeyEnter:
				if m.input.Value() != "" {
					_, err := m.service.AddTodos([]string{m.input.Value()})
					m.finishMutation(err)
					m.adding = false
					m.input.Reset()
					m.input.Blur()
				}
				return m, nil
			default:
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				return m, cmd
			}
		}

		// If we're filtering, handle all keys except ESC and Enter
		if m.filtering {
			switch msg.Code {
			case tea.KeyEsc:
				m.filtering = false
				m.filter = ""
				m.refreshFilter()
				return m, nil
			case tea.KeyEnter:
				m.filtering = false
				return m, nil
			case tea.KeyBackspace:
				if len(m.filter) > 0 {
					m.filter = m.filter[:len(m.filter)-1]
					m.refreshFilter()
				}
				return m, nil
			default:
				m.filter += key
				m.refreshFilter()
				return m, nil
			}
		}

		// Regular key handling when not adding or filtering
		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case " ":
			if len(m.choices) == 0 {
				return m, nil
			}
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}

		case "x":
			m.updateSelected("toggle completion", m.service.ToggleTodos)

		case "/":
			if !m.adding {
				m.filtering = true
				m.filter = ""
				m.refreshFilter()
				return m, nil
			}

		case "a":
			if !m.filtering {
				m.adding = true
				m.input.Reset()
				cmd := m.input.Focus()
				return m, cmd
			}

		case "p":
			if !m.filtering && !m.adding {
				m.setting = true
				return m, nil
			}
		}
	case tea.PasteMsg:
		if m.filtering {
			m.filter += msg.Content
			m.refreshFilter()
			return m, nil
		}
	}

	if m.adding {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

type fileChecked struct {
	update todotxtlib.FileUpdate
	err    error
}

func (m model) checkFile() tea.Cmd {
	check := m.service.FileCheck()
	if check == nil {
		return nil
	}
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		update, err := check()
		return fileChecked{update: update, err: err}
	})
}

func (m *model) refreshFilter() {
	m.choices = m.service.SearchTodos(m.filter)
	clear(m.selected)
	m.cursor = max(0, min(m.cursor, len(m.choices)-1))
}

func (m *model) updateSelected(action string, mutate func([]int) ([]todotxtlib.Todo, error)) {
	if len(m.selected) == 0 {
		return
	}

	indices := make([]int, 0, len(m.selected))
	for row := range m.selected {
		if row < 0 || row >= len(m.choices) {
			m.mutationErr = fmt.Errorf("could not %s for item %d: index out of bounds", action, row+1)
			return
		}
		indices = append(indices, m.choices[row].Index)
	}
	slices.Sort(indices)
	_, err := mutate(indices)
	m.finishMutation(err)
}

func (m *model) finishMutation(err error) {
	m.mutationErr = err
	if err == nil {
		m.refreshFilter()
	}
}
