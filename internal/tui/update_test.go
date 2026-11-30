package tui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gkarolyi/togodo/todotxtlib"
)

func TestUpdateDisplaysSaveErrors(t *testing.T) {
	for _, action := range []string{"add", "toggle", "priority"} {
		t.Run(action, func(t *testing.T) {
			saveErr := errors.New("disk full")
			store := todotxtlib.NewStore([]todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")}, func([]todotxtlib.Todo) error {
				return saveErr
			})
			m := initialModel(store)
			m.selected[0] = struct{}{}
			key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}}
			switch action {
			case "add":
				m.adding = true
				m.input.SetValue("Buy eggs")
				key = tea.KeyMsg{Type: tea.KeyEnter}
			case "priority":
				m.setting = true
				key = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}
			}

			updated, _ := m.Update(key)
			if !strings.Contains(updated.View(), "Could not save changes to disk: disk full") {
				t.Fatalf("View() did not display the save error: %q", updated.View())
			}

			saveErr = nil
			updated, _ = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
			if strings.Contains(updated.View(), "Could not save changes to disk") {
				t.Fatalf("View() still displays the error after a successful save: %q", updated.View())
			}
		})
	}
}

func TestUpdateToggleSavesStore(t *testing.T) {
	var buf bytes.Buffer
	store, saves := savingStore(&buf, []todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")})

	m := initialModel(store)
	m.selected[0] = struct{}{}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	_ = updated

	assertSaved(t, saves, buf.String(), "x Buy milk\n")
}

func TestUpdateAddSavesStore(t *testing.T) {
	var buf bytes.Buffer
	store, saves := savingStore(&buf, nil)

	m := initialModel(store)
	m.adding = true
	m.input.SetValue("Buy milk")

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	_ = updated

	assertSaved(t, saves, buf.String(), "Buy milk\n")
}

func TestUpdateSetPrioritySavesStore(t *testing.T) {
	var buf bytes.Buffer
	store, saves := savingStore(&buf, []todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")})

	m := initialModel(store)
	m.setting = true
	m.selected[0] = struct{}{}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	_ = updated

	assertSaved(t, saves, buf.String(), "(A) Buy milk\n")
}

func savingStore(buf *bytes.Buffer, todos []todotxtlib.Todo) (*todotxtlib.Store, *int) {
	saves := 0
	store := todotxtlib.NewStore(todos, func(todos []todotxtlib.Todo) error {
		saves++
		buf.Reset()
		return todotxtlib.WriteTodos(buf, todos)
	})
	return store, &saves
}

func assertSaved(t *testing.T, saves *int, got, want string) {
	t.Helper()
	if *saves != 1 {
		t.Fatalf("Update() saved %d times, want 1", *saves)
	}
	if got != want {
		t.Fatalf("Update() saved %q, want %q", got, want)
	}
}
