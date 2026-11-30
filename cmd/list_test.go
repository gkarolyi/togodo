package cmd

import (
	"testing"
)

func TestExecuteList_AllTasks(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test listing all tasks with empty search query
	output := executeListForTest(repo, "")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByContext(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering by context
	output := executeListForTest(repo, "@context1")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByProject(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering by project
	output := executeListForTest(repo, "+project1")

	expected := `  1 (B) test todo 2 +project1 @context2
  2 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByPriority(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering by priority
	output := executeListForTest(repo, "(A)")

	expected := `  1 (A) test todo 1 +project2 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByKeyword(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering by keyword
	output := executeListForTest(repo, "todo")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_NoMatches(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering with query that matches nothing
	output := executeListForTest(repo, "nonexistent")

	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_EmptyRepository(t *testing.T) {
	repo, _ := setupEmptyTestRepository(t)

	// Test listing from empty repository
	output := executeListForTest(repo, "")

	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_MultipleFilters(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering with multiple terms
	output := executeListForTest(repo, "test todo")

	expected := `  1 (A) test todo 1 +project2 @context1
  2 (B) test todo 2 +project1 @context2
  3 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_CaseSensitiveSearch(t *testing.T) {
	repo, _ := setupEmptyTestRepository(t)

	// Add tasks with different cases
	repo.Add("Task with UPPERCASE")
	repo.Add("task with lowercase")

	// Test case sensitive search
	output := executeListForTest(repo, "UPPERCASE")

	expected := `  1 Task with UPPERCASE`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterDoneTasks(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filtering for done tasks
	output := executeListForTest(repo, "x ")

	expected := `  1 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterSpecialCharacters(t *testing.T) {
	repo, _ := setupEmptyTestRepository(t)

	// Add task with special characters
	repo.Add("Email user@domain.com about +project due:2024-12-31")

	// Test filtering by email
	output := executeListForTest(repo, "user@domain.com")

	expected := `  1 Email user@domain.com about +project due:2024-12-31`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_FilterByDueDate(t *testing.T) {
	repo, _ := setupEmptyTestRepository(t)

	// Add tasks with due dates
	repo.Add("Task 1 due:2024-12-31")
	repo.Add("Task 2 due:2024-01-01")
	repo.Add("Task 3 no due date")

	// Test filtering by due date
	output := executeListForTest(repo, "due:2024")

	expected := `  1 Task 1 due:2024-12-31
  2 Task 2 due:2024-01-01`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_WhitespaceInFilter(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test filter with leading/trailing whitespace
	output := executeListForTest(repo, "  test todo  ")

	// Should find no matches since the exact string "  test todo  " doesn't exist
	expected := ``

	if output != expected {
		t.Errorf("Expected empty output, got:\n%s", output)
	}
}

func TestExecuteList_QuotedFilter(t *testing.T) {
	repo, _ := setupEmptyTestRepository(t)

	// Add task with exact phrase
	repo.Add("test todo with exact phrase")
	repo.Add("test different todo phrase")

	// Test filtering for exact phrase
	output := executeListForTest(repo, "exact phrase")

	expected := `  1 test todo with exact phrase`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_PriorityOrdering(t *testing.T) {
	repo, _ := setupEmptyTestRepository(t)

	// Add tasks with different priorities
	repo.Add("(C) low priority")
	repo.Add("(A) high priority")
	repo.Add("(B) medium priority")
	repo.Add("no priority")

	// Test listing all tasks to verify ordering
	output := executeListForTest(repo, "")

	expected := `  1 (C) low priority
  2 (A) high priority
  3 (B) medium priority
  4 no priority`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}

func TestExecuteList_Integration(t *testing.T) {
	repo, _ := setupTestRepository(t)

	// Test full integration with complex filter
	output := executeListForTest(repo, "+project1")

	expected := `  1 (B) test todo 2 +project1 @context2
  2 x (C) test todo 3 +project1 @context1`

	if output != expected {
		t.Errorf("Expected output:\n%s\n\nGot:\n%s", expected, output)
	}
}
