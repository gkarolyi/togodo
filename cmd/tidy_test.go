package cmd

import (
	"testing"

	"github.com/gkarolyi/togodo/todotxtlib"
)

func TestTidyCmd_WithDoneTasks(t *testing.T) {
	store, _ := setupTestStore(t)
	service := todotxtlib.NewService(store)

	// Mark one more task as done to have multiple done tasks
	store.ToggleDone(0)

	// Execute tidy
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify two todos were removed
	if len(todos) != 2 {
		t.Fatalf("Expected 2 removed todos, got %d", len(todos))
	}

	output := store.WriteToString()

	expectedOutput := "(B) test todo 2 +project1 @context2\n"

	if output != expectedOutput {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expectedOutput, output)
	}
}

func TestTidyCmd_NoDoneTasks(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := todotxtlib.NewService(store)

	// Add only undone tasks
	store.Add("task 1")
	store.Add("task 2")

	// Execute tidy
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify no todos were removed
	if len(todos) != 0 {
		t.Fatalf("Expected 0 removed todos, got %d", len(todos))
	}

	output := store.WriteToString()

	expectedOutput := "task 1\n" +
		"task 2\n"

	if output != expectedOutput {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expectedOutput, output)
	}
}

func TestTidyCmd_EmptyStore(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := todotxtlib.NewService(store)

	// Execute tidy on empty store
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify no todos were removed
	if len(todos) != 0 {
		t.Fatalf("Expected 0 removed todos, got %d", len(todos))
	}
}

func TestTidyCmd_AllTasksDone(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := todotxtlib.NewService(store)

	// Add tasks and mark them all as done
	store.Add("x task 1")
	store.Add("x task 2")
	store.Add("x task 3")

	// Execute tidy
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify all todos were removed
	if len(todos) != 3 {
		t.Fatalf("Expected 3 removed todos, got %d", len(todos))
	}

	output := store.WriteToString()

	expectedOutput := ""

	if output != expectedOutput {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestTidyCmd_ReturnsRemovedTasks(t *testing.T) {
	store, _ := setupTestStore(t)
	service := todotxtlib.NewService(store)

	// Mark additional task as done
	store.ToggleDone(0)

	// Get done tasks before tidy
	doneTodos := store.ListDone()
	doneCount := len(doneTodos)

	// Execute tidy
	removedTodos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify that done tasks were returned
	if doneCount == 0 {
		t.Error("Expected to have some done tasks to remove")
	}

	if len(removedTodos) != doneCount {
		t.Errorf("Expected %d removed todos, got %d", doneCount, len(removedTodos))
	}
}
