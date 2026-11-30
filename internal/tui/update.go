package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/gkarolyi/togodo/todotxtlib"
)

// Run starts the TUI interface
func Run(store *todotxtlib.Store) error {
	model := initialModel(store)
	var options []tea.ProgramOption
	if term.IsTerminal(os.Stdin.Fd()) {
		options = append(options, tea.WithInput(os.Stdin))
	}
	p := tea.NewProgram(model, options...)
	_, err := p.Run()
	return err
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		key := msg.String()
		if msg.Code == tea.KeySpace && msg.Mod == 0 {
			key = " "
		}
		// If we're setting priority, handle priority keys
		if m.setting {
			switch key {
			case "esc":
				m.setting = false
				return m, nil
			case "a", "b", "c", "d", "A", "B", "C", "D":
				priority := strings.ToUpper(key)
				m.updateSelected("set priority", func(i int) (todotxtlib.Todo, error) {
					return m.store.SetPriority(i, priority)
				})
				m.setting = false
				return m, nil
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
					m.store.Add(m.input.Value())
					m.mutationErr = nil
					m.saveErr = m.store.Save()
					m.choices = m.store.ListAll()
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
				m.choices = m.store.ListAll()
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
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}

		case "x":
			m.updateSelected("toggle completion", m.store.ToggleDone)

		case "/":
			if !m.adding {
				m.filtering = true
				m.filter = ""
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

func (m *model) refreshFilter() {
	m.choices = m.store.Search(m.filter)
	m.cursor = max(0, min(m.cursor, len(m.choices)-1))
}

func (m *model) updateSelected(action string, mutate func(int) (todotxtlib.Todo, error)) {
	m.mutationErr = nil
	changed := false
	for i := range m.selected {
		if _, err := mutate(i); err != nil {
			m.mutationErr = errors.Join(m.mutationErr, fmt.Errorf("could not %s for item %d: %w", action, i+1, err))
			continue
		}
		changed = true
	}
	if changed {
		m.saveErr = m.store.Save()
	}
	m.choices = m.store.ListAll()
}
