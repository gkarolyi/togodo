package todotxtlib

import (
	"bytes"
	"os"
	"testing"
)

func TestWriteTodos(t *testing.T) {
	var buf bytes.Buffer

	err := WriteTodos(&buf, []Todo{{Text: "Buy groceries"}, {Text: "Call mom"}})
	if err != nil {
		t.Fatalf("WriteTodos() error = %v", err)
	}

	want := "Buy groceries\nCall mom\n"
	if buf.String() != want {
		t.Fatalf("WriteTodos() wrote %q, want %q", buf.String(), want)
	}
}

func TestWriteTodoFileTruncatesExistingFile(t *testing.T) {
	path := t.TempDir() + "/todo.txt"
	if err := os.WriteFile(path, []byte("old line\nsecond old line\n"), 0644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	err := WriteTodoFile(path, []Todo{{Text: "new line"}})
	if err != nil {
		t.Fatalf("WriteTodoFile() error = %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	want := "new line\n"
	if string(content) != want {
		t.Fatalf("WriteTodoFile() wrote %q, want %q", string(content), want)
	}
}
