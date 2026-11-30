package cmd

import (
	"testing"
)

func TestExecuteList_AllTasks(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test listing all tasks with empty search query
	output := executeListForTest(t, store, "")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByContext(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering by context
	output := executeListForTest(t, store, "@context1")

	expected := `  1 (A) test todo 1 +project2 @context1
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByProject(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering by project
	output := executeListForTest(t, store, "+project1")

	expected := `  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByPriority(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering by priority
	output := executeListForTest(t, store, "(A)")

	expected := `  1 (A) test todo 1 +project2 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByKeyword(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering by keyword
	output := executeListForTest(t, store, "todo")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_NoMatches(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering with query that matches nothing
	output := executeListForTest(t, store, "nonexistent")

	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_EmptyStore(t *testing.T) {
	store, _ := setupEmptyTestStore(t)

	// Test listing from empty store
	output := executeListForTest(t, store, "")

	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_MultipleFilters(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering with multiple terms
	output := executeListForTest(t, store, "test todo")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_CaseSensitiveSearch(t *testing.T) {
	store, _ := setupEmptyTestStore(t)

	// Add tasks with different cases
	store.Add("Task with UPPERCASE")
	store.Add("task with lowercase")

	// Test case sensitive search
	output := executeListForTest(t, store, "UPPERCASE")

	expected := `  1 Task with UPPERCASE`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterDoneTasks(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filtering for done tasks
	output := executeListForTest(t, store, "x ")

	expected := `  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterSpecialCharacters(t *testing.T) {
	store, _ := setupEmptyTestStore(t)

	// Add task with special characters
	store.Add("Email user@domain.com about +project due:2024-12-31")

	// Test filtering by email
	output := executeListForTest(t, store, "user@domain.com")

	expected := `  1 Email user@domain.com about +project due:2024-12-31`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByDueDate(t *testing.T) {
	store, _ := setupEmptyTestStore(t)

	// Add tasks with due dates
	store.Add("Task 1 due:2024-12-31")
	store.Add("Task 2 due:2024-01-01")
	store.Add("Task 3 no due date")

	// Test filtering by due date
	output := executeListForTest(t, store, "due:2024")

	expected := `  1 Task 1 due:2024-12-31
  2 Task 2 due:2024-01-01`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_WhitespaceInFilter(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test filter with leading/trailing whitespace
	output := executeListForTest(t, store, "  test todo  ")

	// Should find no matches since the exact string "  test todo  " doesn't exist
	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_QuotedFilter(t *testing.T) {
	store, _ := setupEmptyTestStore(t)

	// Add task with exact phrase
	store.Add("test todo with exact phrase")
	store.Add("test different todo phrase")

	// Test filtering for exact phrase
	output := executeListForTest(t, store, "exact phrase")

	expected := `  1 test todo with exact phrase`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_PriorityOrdering(t *testing.T) {
	store, _ := setupEmptyTestStore(t)

	// Add tasks with different priorities
	store.Add("(C) low priority")
	store.Add("(A) high priority")
	store.Add("(B) medium priority")
	store.Add("no priority")

	// Test listing all tasks to verify ordering
	output := executeListForTest(t, store, "")

	expected := `  1 (C) low priority
  2 (A) high priority
  3 (B) medium priority
  4 no priority`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_Integration(t *testing.T) {
	store, _ := setupTestStore(t)

	// Test full integration with complex filter
	output := executeListForTest(t, store, "+project1")

	expected := `  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}
