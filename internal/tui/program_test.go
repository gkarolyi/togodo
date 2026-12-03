package tui

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

func TestProgramEditsFilteredTodos(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	if err := os.WriteFile(path, []byte("Buy milk\nBuy eggs\n"), 0600); err != nil {
		t.Fatal(err)
	}
	service, err := todotxtlib.OpenService(path)
	if err != nil {
		t.Fatal(err)
	}

	keys := " " + // Select milk before filtering.
		"/eggs\r" + // Filter down to eggs. The milk selection must be cleared.
		"x" + // A mutation without a selection must do nothing.
		" pz" + // Select eggs and set priority Z.
		" x" + // Reselect eggs and toggle completion.
		"aBuy bread\r" + // Add a todo outside the current filter.
		"q"

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	final, err := newProgram(
		service,
		tea.WithContext(ctx),
		tea.WithInput(strings.NewReader(keys)),
		tea.WithOutput(io.Discard),
		tea.WithoutRenderer(),
		tea.WithoutSignalHandler(),
	).Run()
	if err != nil {
		t.Fatalf("run TUI: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "Buy bread\nBuy milk\nx (Z) Buy eggs\n"
	if string(content) != want {
		t.Errorf("todo file = %q, want %q", content, want)
	}

	view := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(final.View().Content, "")
	if !strings.Contains(view, "x (Z) Buy eggs") ||
		strings.Contains(view, "Buy milk") || strings.Contains(view, "Buy bread") {
		t.Errorf("expected only the matching todo in the final view, got %q", view)
	}
}

func TestProgramRefreshesAfterExternalSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	if err := todotxtlib.WriteTodoFile(path, []todotxtlib.Todo{todotxtlib.NewTodo("Milk")}); err != nil {
		t.Fatal(err)
	}
	service, err := todotxtlib.OpenService(path)
	if err != nil {
		t.Fatal(err)
	}
	external, err := todotxtlib.OpenService(path)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var externalSaveErr error
	saved := false
	final, err := newProgram(
		service,
		tea.WithContext(ctx),
		tea.WithInput(nil),
		tea.WithOutput(io.Discard),
		tea.WithoutRenderer(),
		tea.WithoutSignalHandler(),
		tea.WithFilter(func(current tea.Model, msg tea.Msg) tea.Msg {
			if _, ok := msg.(fileChecked); !ok {
				return msg
			}
			if !saved {
				saved = true
				_, externalSaveErr = external.AddTodos([]string{"Eggs"})
			}
			if externalSaveErr != nil || strings.Contains(current.View().Content, "Eggs") {
				return tea.QuitMsg{}
			}
			return msg
		}),
	).Run()
	if externalSaveErr != nil {
		t.Fatalf("external save: %v", externalSaveErr)
	}
	if err != nil {
		t.Fatalf("waiting for TUI to refresh: %v", err)
	}
	if view := final.View().Content; !strings.Contains(view, "Eggs") || !strings.Contains(view, "Milk") {
		t.Fatalf("expected both todos after external save, got %q", view)
	}
}
