package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

// testTodos returns a slice of test todos for use in tests
var testTodos = []todotxtlib.Todo{
	todotxtlib.NewTodo("(A) test todo 1 +project2 @context1"),
	todotxtlib.NewTodo("(B) test todo 2 +project1 @context2"),
	todotxtlib.NewTodo("x (C) test todo 3 +project1 @context1"),
}

// setupEmptyTestService creates a service with an empty buffer for testing.
func setupEmptyTestService(tb testing.TB, texts ...string) (*todotxtlib.Service, *bytes.Buffer) {
	var buf bytes.Buffer
	todos := make([]todotxtlib.Todo, 0, len(texts))
	for _, text := range texts {
		todos = append(todos, todotxtlib.NewTodo(text))
	}
	return todotxtlib.NewService(todos, func(todos []todotxtlib.Todo) error {
		buf.Reset()
		return todotxtlib.WriteTodos(&buf, todos)
	}), &buf
}

// setupTestService creates a service with pre-populated test data.
func setupTestService(tb testing.TB) (*todotxtlib.Service, *bytes.Buffer) {
	var buf bytes.Buffer
	if err := todotxtlib.WriteTodos(&buf, testTodos); err != nil {
		tb.Fatalf("Failed to write test todos: %v", err)
	}

	return todotxtlib.NewService(testTodos, func(todos []todotxtlib.Todo) error {
		buf.Reset()
		return todotxtlib.WriteTodos(&buf, todos)
	}), &buf
}

// assertNoError asserts that the provided error is nil
func assertNoError(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatalf("Expected no error, got: %v", err)
	}
}

// assertError asserts that the provided error is not nil
func assertError(tb testing.TB, err error) {
	tb.Helper()
	if err == nil {
		tb.Fatal("Expected an error, but got nil")
	}
}

// assertContains asserts that the text contains the expected substring
func assertContains(tb testing.TB, text, substring string) {
	tb.Helper()
	if !strings.Contains(text, substring) {
		tb.Fatalf("Expected text to contain '%s', but it didn't. Text: '%s'", substring, text)
	}
}

// executeListForTest executes the list search and returns formatted output for testing
func executeListForTest(t testing.TB, service *todotxtlib.Service, searchQuery string) string {
	t.Helper()
	var out bytes.Buffer
	command := newListCmd(func() (*todotxtlib.Service, error) {
		return service, nil
	}, cli.NewPresenter(&out))
	if searchQuery != "" {
		command.SetArgs([]string{searchQuery})
	} else {
		command.SetArgs([]string{})
	}
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(out.String(), "\n")
}
