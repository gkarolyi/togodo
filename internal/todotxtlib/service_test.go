package todotxtlib

import (
	"testing"
)

// TestService_AddTodos_SingleTask tests adding a single task
func TestService_AddTodos_SingleTask(t *testing.T) {
	store, buf := setupEmptyTestStore(t)
	service := &Service{store: store}

	todos, err := service.AddTodos([]string{"(A) task one"})

	assertNoError(t, err)
	assertTodoCount(t, todos, 1)
	assertTodoText(t, todos[0], "(A) task one")

	// Verify saved to store
	output := buf.String()
	expectedOutput := "(A) task one\n"
	if output != expectedOutput {
		t.Errorf("Expected:\n%s\nGot:\n%s", expectedOutput, output)
	}
}

// TestService_AddTodos_MultipleTasks tests adding multiple tasks
func TestService_AddTodos_MultipleTasks(t *testing.T) {
	store, buf := setupEmptyTestStore(t)
	service := &Service{store: store}

	todos, err := service.AddTodos([]string{
		"(A) task one",
		"(B) task two",
		"task three",
	})

	assertNoError(t, err)
	assertTodoCount(t, todos, 3)

	// Verify all saved
	output := buf.String()
	assertContains(t, output, "(A) task one")
	assertContains(t, output, "(B) task two")
	assertContains(t, output, "task three")
}

// TestService_AddTodos_AutomaticSorting tests that added todos are sorted
func TestService_AddTodos_AutomaticSorting(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add in "wrong" order
	_, err := service.AddTodos([]string{
		"(C) low priority",
		"(A) high priority",
		"(B) medium priority",
	})
	assertNoError(t, err)

	// Verify sorted correctly
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 3)
	assertTodoPriority(t, allTodos[0], "A")
	assertTodoPriority(t, allTodos[1], "B")
	assertTodoPriority(t, allTodos[2], "C")
}

// TestService_ToggleTodos_SingleTask tests toggling a single task
func TestService_ToggleTodos_SingleTask(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add a task
	service.AddTodos([]string{"(A) task one"})

	// Toggle it
	todos, err := service.ToggleTodos([]int{0})

	assertNoError(t, err)
	assertTodoCount(t, todos, 1)
	assertTodoCompleted(t, todos[0], true)

	// Verify in store
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 1)
	assertTodoCompleted(t, allTodos[0], true)
}

// TestService_ToggleTodos_MultipleTasks tests toggling multiple tasks
func TestService_ToggleTodos_MultipleTasks(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add tasks
	service.AddTodos([]string{
		"(A) task one",
		"(B) task two",
		"(C) task three",
	})

	// Toggle first and third (before sorting, they're at positions 0 and 2)
	todos, err := service.ToggleTodos([]int{0, 2})

	assertNoError(t, err)
	assertTodoCount(t, todos, 2)
	assertTodoCompleted(t, todos[0], true)
	assertTodoCompleted(t, todos[1], true)

	// Verify in store
	// After sorting, done tasks move to the end
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 3)

	// Count completed tasks
	completedCount := 0
	for _, todo := range allTodos {
		if todo.Done {
			completedCount++
		}
	}
	if completedCount != 2 {
		t.Errorf("Expected 2 completed tasks, got %d", completedCount)
	}
}

// TestService_ToggleTodos_ToggleBack tests toggling a task back to not done
func TestService_ToggleTodos_ToggleBack(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add and toggle a task
	service.AddTodos([]string{"(A) task one"})
	service.ToggleTodos([]int{0})

	// Toggle it back
	todos, err := service.ToggleTodos([]int{0})

	assertNoError(t, err)
	assertTodoCount(t, todos, 1)
	assertTodoCompleted(t, todos[0], false)
}

// TestService_ToggleTodos_InvalidIndex tests toggling with an invalid index
func TestService_ToggleTodos_InvalidIndex(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{"(A) task one"})

	// Try to toggle non-existent index
	_, err := service.ToggleTodos([]int{99})

	assertError(t, err)
}

// TestService_SetPriorities_SingleTask tests setting priority on a single task
func TestService_SetPriorities_SingleTask(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add a task without priority
	service.AddTodos([]string{"task one"})

	// Set priority
	todos, err := service.SetPriorities([]int{0}, "A")

	assertNoError(t, err)
	assertTodoCount(t, todos, 1)
	assertTodoPriority(t, todos[0], "A")

	// Verify in store
	allTodos := store.ListAll()
	assertTodoPriority(t, allTodos[0], "A")
}

// TestService_SetPriorities_MultipleTasks tests setting priority on multiple tasks
func TestService_SetPriorities_MultipleTasks(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add tasks
	service.AddTodos([]string{
		"task one",
		"task two",
		"task three",
	})

	// Set priority on first and third
	todos, err := service.SetPriorities([]int{0, 2}, "B")

	assertNoError(t, err)
	assertTodoCount(t, todos, 2)
	assertTodoPriority(t, todos[0], "B")
	assertTodoPriority(t, todos[1], "B")

	// Verify in store
	allTodos := store.ListAll()
	assertTodoPriority(t, allTodos[0], "B")
	assertTodoPriority(t, allTodos[1], "") // No priority set
	assertTodoPriority(t, allTodos[2], "B")
}

// TestService_SetPriorities_NoSorting tests that SetPriorities doesn't sort
func TestService_SetPriorities_NoSorting(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add tasks - they will be sorted by AddTodos
	// After sorting: A, B, C (by priority)
	service.AddTodos([]string{
		"(C) task one",
		"(B) task two",
		"(A) task three",
	})

	// Get initial order after AddTodos sorting
	beforeTodos := store.ListAll()
	firstTaskText := beforeTodos[0].Text
	secondTaskText := beforeTodos[1].Text

	// Changing C to A would move the task ahead of B if we sorted.
	_, err := service.SetPriorities([]int{2}, "a")
	assertNoError(t, err)

	// Verify order is preserved (no sorting after SetPriorities)
	allTodos := store.ListAll()
	assertTodoText(t, allTodos[0], firstTaskText)
	assertTodoText(t, allTodos[1], secondTaskText)
	// Third task should have new priority but stay in same position
	assertTodoPriority(t, allTodos[2], "A")
}

// TestService_SetPriorities_InvalidIndex tests setting priority with invalid index
func TestService_SetPriorities_InvalidIndex(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{"task one"})

	// Try to set priority on non-existent index
	_, err := service.SetPriorities([]int{99}, "A")

	assertError(t, err)
}

// TestService_RemoveDoneTodos_EmptyList tests removing done todos from empty list
func TestService_RemoveDoneTodos_EmptyList(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	todos, err := service.RemoveDoneTodos()

	assertNoError(t, err)
	assertTodoCount(t, todos, 0)
}

// TestService_RemoveDoneTodos_NoDoneTodos tests removing when no todos are done
func TestService_RemoveDoneTodos_NoDoneTodos(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{
		"(A) task one",
		"(B) task two",
	})

	todos, err := service.RemoveDoneTodos()

	assertNoError(t, err)
	assertTodoCount(t, todos, 0)

	// Verify all tasks still present
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 2)
}

// TestService_RemoveDoneTodos_SomeDone tests removing some done todos
func TestService_RemoveDoneTodos_SomeDone(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{
		"(A) task one",
		"(B) task two",
		"(C) task three",
	})

	// Mark first and third as done
	service.ToggleTodos([]int{0, 2})

	// Remove done todos
	todos, err := service.RemoveDoneTodos()

	assertNoError(t, err)
	assertTodoCount(t, todos, 2)

	// Verify only undone task remains
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 1)
	assertTodoText(t, allTodos[0], "(B) task two")
}

// TestService_RemoveDoneTodos_AllDone tests removing when all todos are done
func TestService_RemoveDoneTodos_AllDone(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{
		"(A) task one",
		"(B) task two",
	})

	// Mark all as done
	service.ToggleTodos([]int{0, 1})

	// Remove done todos
	todos, err := service.RemoveDoneTodos()

	assertNoError(t, err)
	assertTodoCount(t, todos, 2)

	// Verify all removed
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 0)
}

func TestServiceToggleRejectsEntireInvalidBatch(t *testing.T) {
	saves := 0
	store := newStore([]Todo{NewTodo("Buy milk")}, func([]Todo) error {
		saves++
		return nil
	})

	service := &Service{store: store}
	_, err := service.ToggleTodos([]int{0, 1})
	if err == nil {
		t.Fatal("ToggleTodos accepted an out-of-bounds index")
	}
	if saves != 0 || store.ListAll()[0].Done {
		t.Fatalf("invalid batch changed the store or saved: todos=%v, saves=%d", store.ListAll(), saves)
	}
}

func TestServiceToggleRejectsDuplicateTargets(t *testing.T) {
	saves := 0
	service := NewService([]Todo{NewTodo("Milk"), NewTodo("Eggs")}, func([]Todo) error {
		saves++
		return nil
	})
	if _, err := service.ToggleTodos([]int{0, 1, 0}); err == nil {
		t.Fatal("accepted duplicate targets")
	}
	if todos := service.SearchTodos(""); saves != 0 || todos[0].Done || todos[1].Done {
		t.Fatalf("duplicate targets changed todos or saved: todos=%v, saves=%d", todos, saves)
	}
}

// TestService_SearchTodos_NoResults tests searching with no matches
func TestService_SearchTodos_NoResults(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{
		"(A) task one +project1",
		"(B) task two +project2",
	})

	todos := service.SearchTodos("+project3")
	if len(todos) != 0 {
		t.Fatalf("got %d matches, want 0", len(todos))
	}
}

// TestService_SearchTodos_WithResults tests searching with matches
func TestService_SearchTodos_WithResults(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{
		"(A) task one +project1 @work",
		"(B) task two +project2 @home",
		"(C) task three +project1 @home",
	})

	// Search for project1
	todos := service.SearchTodos("+project1")
	if len(todos) != 2 {
		t.Fatalf("got %d matches, want 2", len(todos))
	}
	assertContains(t, todos[0].Text, "+project1")
	assertContains(t, todos[1].Text, "+project1")
}

// TestService_SearchTodos_ContextSearch tests searching by context
func TestService_SearchTodos_ContextSearch(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	service.AddTodos([]string{
		"(A) task one @work",
		"(B) task two @home",
		"(C) task three @work",
	})

	// Search for @work
	todos := service.SearchTodos("@work")
	if len(todos) != 2 {
		t.Fatalf("got %d matches, want 2", len(todos))
	}
	assertContains(t, todos[0].Text, "@work")
	assertContains(t, todos[1].Text, "@work")
}

// TestService_Integration_FullWorkflow tests a complete workflow
func TestService_Integration_FullWorkflow(t *testing.T) {
	store, _ := setupEmptyTestStore(t)
	service := &Service{store: store}

	// Add some tasks
	addedTodos, err := service.AddTodos([]string{
		"(A) task one +project @work",
		"(B) task two +project",
		"task three",
	})
	assertNoError(t, err)
	assertTodoCount(t, addedTodos, 3)

	// Toggle one task to done
	toggledTodos, err := service.ToggleTodos([]int{1})
	assertNoError(t, err)
	assertTodoCount(t, toggledTodos, 1)
	assertTodoCompleted(t, toggledTodos[0], true)

	// Set priority on a task
	priTodos, err := service.SetPriorities([]int{2}, "C")
	assertNoError(t, err)
	assertTodoCount(t, priTodos, 1)
	assertTodoPriority(t, priTodos[0], "C")

	// Search for project
	searchTodos := service.SearchTodos("+project")
	if len(searchTodos) != 2 {
		t.Fatalf("got %d matches, want 2", len(searchTodos))
	}

	// Remove done todos
	removedTodos, err := service.RemoveDoneTodos()
	assertNoError(t, err)
	assertTodoCount(t, removedTodos, 1)

	// Verify final state
	allTodos := store.ListAll()
	assertTodoCount(t, allTodos, 2)
}
