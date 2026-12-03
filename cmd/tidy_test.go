package cmd

import (
	"testing"
)

func TestTidyCmd_WithDoneTasks(t *testing.T) {
	service, buf := setupTestService(t)

	// Mark one more task as done to have multiple done tasks
	_, err := service.ToggleTodos([]int{0})
	assertNoError(t, err)

	// Execute tidy
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify two todos were removed
	if len(todos) != 2 {
		t.Fatalf("Expected 2 removed todos, got %d", len(todos))
	}

	output := buf.String()

	expectedOutput := "(B) test todo 2 +project1 @context2\n"

	if output != expectedOutput {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expectedOutput, output)
	}
}

func TestTidyCmd_NoDoneTasks(t *testing.T) {
	service, buf := setupEmptyTestService(t, "task 1", "task 2")

	// Execute tidy
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify no todos were removed
	if len(todos) != 0 {
		t.Fatalf("Expected 0 removed todos, got %d", len(todos))
	}

	output := buf.String()

	expectedOutput := "task 1\n" +
		"task 2\n"

	if output != expectedOutput {
		t.Errorf("Expected output:\n%s\nGot:\n%s", expectedOutput, output)
	}
}

func TestTidyCmd_EmptyStore(t *testing.T) {
	service, _ := setupEmptyTestService(t)

	// Execute tidy on empty store
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify no todos were removed
	if len(todos) != 0 {
		t.Fatalf("Expected 0 removed todos, got %d", len(todos))
	}
}

func TestTidyCmd_AllTasksDone(t *testing.T) {
	service, buf := setupEmptyTestService(t, "x task 1", "x task 2", "x task 3")

	// Execute tidy
	todos, err := service.RemoveDoneTodos()
	assertNoError(t, err)

	// Verify all todos were removed
	if len(todos) != 3 {
		t.Fatalf("Expected 3 removed todos, got %d", len(todos))
	}

	output := buf.String()

	expectedOutput := ""

	if output != expectedOutput {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestTidyCmd_ReturnsRemovedTasks(t *testing.T) {
	service, _ := setupTestService(t)

	// Mark additional task as done
	_, err := service.ToggleTodos([]int{0})
	assertNoError(t, err)

	// Get done tasks before tidy
	doneCount := len(service.SearchTodos("x "))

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
