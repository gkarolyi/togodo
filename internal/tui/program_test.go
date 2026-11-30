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
	"github.com/gkarolyi/togodo/todotxtlib"
)

func TestProgramEditsFilteredTodos(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	if err := os.WriteFile(path, []byte("Buy milk\nBuy eggs\n"), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := todotxtlib.NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}

	keys := " " + // Select milk before filtering.
		"/eggs\r" + // Filter down to eggs. The milk selection must be cleared.
		"x" + // A mutation without a selection must do nothing.
		" pa" + // Select eggs and set priority A.
		" x" + // Reselect eggs and toggle completion.
		"aBuy bread\r" + // Add a todo outside the current filter.
		"q"

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	final, err := newProgram(
		todotxtlib.NewService(store),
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
	want := "Buy bread\nBuy milk\nx (A) Buy eggs\n"
	if string(content) != want {
		t.Errorf("todo file = %q, want %q", content, want)
	}

	view := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(final.View().Content, "")
	if !strings.Contains(view, "x (A) Buy eggs") ||
		strings.Contains(view, "Buy milk") || strings.Contains(view, "Buy bread") {
		t.Errorf("expected only the matching todo in the final view, got %q", view)
	}
}
