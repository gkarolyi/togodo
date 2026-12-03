package cli

import (
	"bytes"
	"testing"

	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

func TestPresenterPrintListWritesToWriter(t *testing.T) {
	var buf bytes.Buffer
	presenter := NewPresenter(&buf)

	err := presenter.PrintList([]todotxtlib.Todo{{Text: "Buy groceries"}, {Text: "Call mom"}})
	if err != nil {
		t.Fatalf("PrintList() error = %v", err)
	}

	want := "  1 Buy groceries\n  2 Call mom\n"
	if buf.String() != want {
		t.Fatalf("PrintList() wrote %q, want %q", buf.String(), want)
	}
}
