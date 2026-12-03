package cmd

import (
	"testing"
)

func TestExecuteList_AllTasks(t *testing.T) {
	service, _ := setupTestService(t)

	// Test listing all tasks with empty search query
	output := executeListForTest(t, service, "")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByContext(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering by context
	output := executeListForTest(t, service, "@context1")

	expected := `  1 (A) test todo 1 +project2 @context1
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByProject(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering by project
	output := executeListForTest(t, service, "+project1")

	expected := `  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByPriority(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering by priority
	output := executeListForTest(t, service, "(A)")

	expected := `  1 (A) test todo 1 +project2 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByKeyword(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering by keyword
	output := executeListForTest(t, service, "todo")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_NoMatches(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering with query that matches nothing
	output := executeListForTest(t, service, "nonexistent")

	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_EmptyStore(t *testing.T) {
	service, _ := setupEmptyTestService(t)

	// Test listing from empty store
	output := executeListForTest(t, service, "")

	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_MultipleFilters(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering with multiple terms
	output := executeListForTest(t, service, "test todo")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_CaseSensitiveSearch(t *testing.T) {
	service, _ := setupEmptyTestService(t, "Task with UPPERCASE", "task with lowercase")

	// Test case sensitive search
	output := executeListForTest(t, service, "UPPERCASE")

	expected := `  1 Task with UPPERCASE`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterDoneTasks(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filtering for done tasks
	output := executeListForTest(t, service, "x ")

	expected := `  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterSpecialCharacters(t *testing.T) {
	service, _ := setupEmptyTestService(t, "Email user@domain.com about +project due:2024-12-31")

	// Test filtering by email
	output := executeListForTest(t, service, "user@domain.com")

	expected := `  1 Email user@domain.com about +project due:2024-12-31`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByDueDate(t *testing.T) {
	service, _ := setupEmptyTestService(t, "Task 1 due:2024-12-31", "Task 2 due:2024-01-01", "Task 3 no due date")

	// Test filtering by due date
	output := executeListForTest(t, service, "due:2024")

	expected := `  1 Task 1 due:2024-12-31
  2 Task 2 due:2024-01-01`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_WhitespaceInFilter(t *testing.T) {
	service, _ := setupTestService(t)

	// Test filter with leading/trailing whitespace
	output := executeListForTest(t, service, "  test todo  ")

	// Should find no matches since the exact string "  test todo  " doesn't exist
	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_QuotedFilter(t *testing.T) {
	service, _ := setupEmptyTestService(t, "test todo with exact phrase", "test different todo phrase")

	// Test filtering for exact phrase
	output := executeListForTest(t, service, "exact phrase")

	expected := `  1 test todo with exact phrase`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_PriorityOrdering(t *testing.T) {
	service, _ := setupEmptyTestService(t, "(C) low priority", "(A) high priority", "(B) medium priority", "no priority")

	// Test listing all tasks to verify ordering
	output := executeListForTest(t, service, "")

	expected := `  1 (C) low priority
  2 (A) high priority
  3 (B) medium priority
  4 no priority`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_Integration(t *testing.T) {
	service, _ := setupTestService(t)

	// Test full integration with complex filter
	output := executeListForTest(t, service, "+project1")

	expected := `  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}
