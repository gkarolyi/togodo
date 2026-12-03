package todotxtlib

import (
	"strings"
	"testing"
)

func TestReadTodos(t *testing.T) {
	todos, err := ReadTodos(strings.NewReader("Buy groceries\n\nCall mom\n"))
	if err != nil {
		t.Fatalf("ReadTodos() error = %v", err)
	}

	if len(todos) != 2 {
		t.Fatalf("ReadTodos() returned %d todos, want 2", len(todos))
	}
	if todos[0].Text != "Buy groceries" || todos[1].Text != "Call mom" {
		t.Fatalf("ReadTodos() = %#v", todos)
	}
}

func TestReadTodoFile(t *testing.T) {
	path := t.TempDir() + "/todo.txt"
	if err := WriteTodoFile(path, []Todo{{Text: "Buy groceries"}}); err != nil {
		t.Fatalf("WriteTodoFile() error = %v", err)
	}

	todos, err := ReadTodoFile(path)
	if err != nil {
		t.Fatalf("ReadTodoFile() error = %v", err)
	}
	if len(todos) != 1 || todos[0].Text != "Buy groceries" {
		t.Fatalf("ReadTodoFile() = %#v", todos)
	}
}

func TestReadTodoFileReturnsEmptyTodosForMissingFile(t *testing.T) {
	todos, err := ReadTodoFile(t.TempDir() + "/missing.txt")
	if err != nil {
		t.Fatalf("ReadTodoFile() error = %v, want nil", err)
	}
	if len(todos) != 0 {
		t.Fatalf("ReadTodoFile() returned %#v, want empty slice", todos)
	}
}
