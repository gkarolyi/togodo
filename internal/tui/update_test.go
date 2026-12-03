package tui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

func TestUpdateDisplaysSaveErrors(t *testing.T) {
	for _, action := range []string{"add", "toggle", "priority"} {
		t.Run(action, func(t *testing.T) {
			saveErr := errors.New("disk full")
			service := todotxtlib.NewService([]todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")}, func([]todotxtlib.Todo) error {
				return saveErr
			})
			m := initialModel(service)
			m.selected[0] = struct{}{}
			key := tea.KeyPressMsg{Code: 'x', Text: "x"}
			switch action {
			case "add":
				m.adding = true
				m.input.SetValue("Buy eggs")
				key = tea.KeyPressMsg{Code: tea.KeyEnter}
			case "priority":
				m.setting = true
				key = tea.KeyPressMsg{Code: 'a', Text: "a"}
			}

			updated, _ := m.Update(key)
			if !strings.Contains(updated.View().Content, "failed to save todos: disk full") {
				t.Fatalf("View() did not display the save error: %q", updated.View().Content)
			}
			if got := service.SearchTodos(""); len(got) != 1 || got[0].Text != "Buy milk" {
				t.Fatalf("failed save changed the todos to %v", got)
			}

			saveErr = nil
			updated, _ = updated.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
			if strings.Contains(updated.View().Content, "failed to save todos") {
				t.Fatalf("View() still displays the error after a successful save: %q", updated.View().Content)
			}
		})
	}
}

func TestUpdateReportsInvalidSelections(t *testing.T) {
	for _, tc := range []struct {
		action string
		key    rune
		saved  string
	}{
		{"toggle completion", 'x', "x Buy milk\n"},
		{"set priority", 'a', "(A) Buy milk\n"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			var buf bytes.Buffer
			service, saves := savingService(&buf, []todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")})
			m := initialModel(service)
			m.selected[1] = struct{}{}
			m.setting = tc.key == 'a'
			key := tea.KeyPressMsg{Code: tc.key, Text: string(tc.key)}

			updated, _ := m.Update(key)
			wantError := "could not " + tc.action + " for item 2: index out of bounds"
			if !strings.Contains(updated.View().Content, wantError) {
				t.Fatalf("View() did not display the mutation error: %q", updated.View().Content)
			}
			if *saves != 0 {
				t.Fatalf("Update() saved %d times with no valid selection, want 0", *saves)
			}

			m = updated.(model)
			m.setting = tc.key == 'a'
			m.selected[0] = struct{}{}
			updated, _ = m.Update(key)
			if !strings.Contains(updated.View().Content, wantError) {
				t.Fatalf("View() did not display the error for the invalid selection: %q", updated.View().Content)
			}
			if *saves != 0 {
				t.Fatalf("saved %d times for an invalid batch", *saves)
			}
			m = updated.(model)
			delete(m.selected, 1)
			m.setting = tc.key == 'a'
			m.Update(key)
			assertSaved(t, saves, buf.String(), tc.saved)
		})
	}
}

func TestUpdateToggleSavesStore(t *testing.T) {
	var buf bytes.Buffer
	service, saves := savingService(&buf, []todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")})

	m := initialModel(service)
	m.selected[0] = struct{}{}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	_ = updated

	assertSaved(t, saves, buf.String(), "x Buy milk\n")
}

func TestUpdateToggleTargetsFilteredTodo(t *testing.T) {
	var buf bytes.Buffer
	service, saves := savingService(&buf, []todotxtlib.Todo{
		todotxtlib.NewTodo("Buy milk"),
		todotxtlib.NewTodo("Buy eggs"),
	})
	m := initialModel(service)
	m.filter = "eggs"
	m.refreshFilter()

	selected, _ := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	updated, _ := selected.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	assertSaved(t, saves, buf.String(), "Buy milk\nx Buy eggs\n")
	got := updated.(model)
	if len(got.selected) != 0 || len(got.choices) != 1 || got.choices[0].Text != "x Buy eggs" {
		t.Fatalf("unexpected filtered view after toggle: choices=%v, selected=%v", got.choices, got.selected)
	}
}

func TestUpdateAddSavesStore(t *testing.T) {
	var buf bytes.Buffer
	service, saves := savingService(&buf, nil)

	m := initialModel(service)
	m.adding = true
	m.input.SetValue("Buy milk")

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	_ = updated

	assertSaved(t, saves, buf.String(), "Buy milk\n")
}

func TestUpdateSetPrioritySavesStore(t *testing.T) {
	var buf bytes.Buffer
	service, saves := savingService(&buf, []todotxtlib.Todo{todotxtlib.NewTodo("Buy milk")})

	m := initialModel(service)
	m.setting = true
	m.selected[0] = struct{}{}

	updated, _ := m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	_ = updated

	assertSaved(t, saves, buf.String(), "(A) Buy milk\n")
}

func savingService(buf *bytes.Buffer, todos []todotxtlib.Todo) (*todotxtlib.Service, *int) {
	saves := 0
	service := todotxtlib.NewService(todos, func(todos []todotxtlib.Todo) error {
		saves++
		buf.Reset()
		return todotxtlib.WriteTodos(buf, todos)
	})
	return service, &saves
}

func TestUpdateClearsPriority(t *testing.T) {
	var buf bytes.Buffer
	service, saves := savingService(&buf, []todotxtlib.Todo{todotxtlib.NewTodo("(Z) Milk")})
	m := initialModel(service)
	m.selected[0] = struct{}{}
	m.setting = true
	m.Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	assertSaved(t, saves, buf.String(), "Milk\n")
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
