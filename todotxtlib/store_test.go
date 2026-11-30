package todotxtlib

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"
)

func TestNewStore(t *testing.T) {
	store := NewStore([]Todo{{Text: "Test todo 1"}, {Text: "Test todo 2"}}, nil)

	todos := store.ListAll()
	if len(todos) != 2 {
		t.Fatalf("ListAll() returned %d todos, want 2", len(todos))
	}
}

func TestNewFileStore(t *testing.T) {
	t.Run("creates store for missing file", func(t *testing.T) {
		store, err := NewFileStore(filepath.Join(t.TempDir(), "todo.txt"))
		if err != nil {
			t.Fatalf("NewFileStore() error = %v, want nil", err)
		}

		todos := store.ListAll()
		if len(todos) != 0 {
			t.Fatalf("ListAll() returned %d todos, want 0", len(todos))
		}
	})

	t.Run("creates store with existing content", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "todo.txt")
		if err := WriteTodoFile(path, createTestTodos()); err != nil {
			t.Fatalf("WriteTodoFile() error = %v", err)
		}

		store, err := NewFileStore(path)
		if err != nil {
			t.Fatalf("NewFileStore() error = %v, want nil", err)
		}

		todos := store.ListAll()
		if len(todos) != 3 {
			t.Fatalf("ListAll() returned %d todos, want 3", len(todos))
		}
	})
}

func TestStore_Add(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("adds new todo", func(t *testing.T) {
		todo := store.Add("Test todo 3")
		if todo.Text != "Test todo 3" {
			t.Errorf("Add() returned todo with text %s, want Test todo 3", todo.Text)
		}

		todos := store.ListAll()
		if len(todos) != 4 {
			t.Errorf("expected 4 todos, got %d", len(todos))
		}
	})
}

func TestStore_Remove(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("removes todo by index", func(t *testing.T) {
		todo, err := store.Remove(0)
		if err != nil {
			t.Errorf("Remove() error = %v, want nil", err)
		}
		if todo.Text != "(A) test todo 1 +project2 @context1" {
			t.Errorf("Remove() returned todo with text %s, want (A) test todo 1 +project2 @context1", todo.Text)
		}

		todos := store.ListAll()
		if len(todos) != 2 {
			t.Errorf("expected 2 todos, got %d", len(todos))
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.Remove(999)
		if err == nil {
			t.Error("Remove() expected error for invalid index, got nil")
		}
	})
}

func TestStore_Update(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("updates todo by index", func(t *testing.T) {
		todo, err := store.Update(0, NewTodo("Test todo 1 updated"))
		if err != nil {
			t.Errorf("Update() error = %v, want nil", err)
		}
		if todo.Text != "Test todo 1 updated" {
			t.Errorf("Update() returned todo with text %s, want Test todo 1 updated", todo.Text)
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.Update(999, NewTodo("Test todo 1 updated"))
		if err == nil {
			t.Error("Update() expected error for invalid index, got nil")
		}
	})
}

func TestStore_ToggleDone(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("sets a not done todo to done", func(t *testing.T) {
		todo, err := store.ToggleDone(0)
		if err != nil {
			t.Errorf("ToggleDone() error = %v, want nil", err)
		}
		if !todo.Done {
			t.Error("ToggleDone() returned todo with done status false, want true")
		}
	})

	t.Run("sets a done todo to not done", func(t *testing.T) {
		todo, err := store.ToggleDone(2)
		if err != nil {
			t.Errorf("ToggleDone() error = %v, want nil", err)
		}
		if todo.Done {
			t.Error("ToggleDone() returned todo with done status true, want false")
		}
	})
}

func TestStore_SetPriority(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("sets priority for a todo", func(t *testing.T) {
		todo, err := store.SetPriority(0, "A")
		if err != nil {
			t.Errorf("SetPriority() error = %v, want nil", err)
		}
		if todo.Priority != "A" {
			t.Errorf("SetPriority() returned todo with priority %s, want A", todo.Priority)
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.SetPriority(999, "A")
		if err == nil {
			t.Error("SetPriority() expected error for invalid index, got nil")
		}
	})
}

func TestStore_SetContexts(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("sets contexts for a todo", func(t *testing.T) {
		todo, err := store.SetContexts(0, []string{"@work", "@home"})
		if err != nil {
			t.Errorf("SetContexts() error = %v, want nil", err)
		}
		if len(todo.Contexts) != 2 {
			t.Errorf("SetContexts() returned todo with %d contexts, want 2", len(todo.Contexts))
		}
		if todo.Contexts[0] != "@home" || todo.Contexts[1] != "@work" {
			t.Errorf("SetContexts() returned contexts %v, want [@home @work]", todo.Contexts)
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.SetContexts(999, []string{"@work"})
		if err == nil {
			t.Error("SetContexts() expected error for invalid index, got nil")
		}
	})
}

func TestStore_SetProjects(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("sets projects for a todo", func(t *testing.T) {
		todo, err := store.SetProjects(0, []string{"+work", "+home"})
		if err != nil {
			t.Errorf("SetProjects() error = %v, want nil", err)
		}
		if len(todo.Projects) != 2 {
			t.Errorf("SetProjects() returned todo with %d projects, want 2", len(todo.Projects))
		}
		if todo.Projects[0] != "+home" || todo.Projects[1] != "+work" {
			t.Errorf("SetProjects() returned projects %v, want [+home +work]", todo.Projects)
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.SetProjects(999, []string{"+work"})
		if err == nil {
			t.Error("SetProjects() expected error for invalid index, got nil")
		}
	})
}

func TestStore_AddContext(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("adds context to a todo", func(t *testing.T) {
		todo, err := store.AddContext(0, "@work")
		if err != nil {
			t.Errorf("AddContext() error = %v, want nil", err)
		}
		if !slices.Contains(todo.Contexts, "@work") {
			t.Error("AddContext() did not add @work context")
		}
	})

	t.Run("does not add duplicate context", func(t *testing.T) {
		todo, err := store.AddContext(0, "@context1")
		if err != nil {
			t.Errorf("AddContext() error = %v, want nil", err)
		}
		count := 0
		for _, ctx := range todo.Contexts {
			if ctx == "@context1" {
				count++
			}
		}
		if count != 1 {
			t.Errorf("AddContext() added duplicate context, found %d occurrences", count)
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.AddContext(999, "@work")
		if err == nil {
			t.Error("AddContext() expected error for invalid index, got nil")
		}
	})
}

func TestStore_AddProject(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("adds project to a todo", func(t *testing.T) {
		todo, err := store.AddProject(0, "+work")
		if err != nil {
			t.Errorf("AddProject() error = %v, want nil", err)
		}
		if !slices.Contains(todo.Projects, "+work") {
			t.Error("AddProject() did not add +work project")
		}
	})

	t.Run("does not add duplicate project", func(t *testing.T) {
		todo, err := store.AddProject(0, "+project2")
		if err != nil {
			t.Errorf("AddProject() error = %v, want nil", err)
		}
		count := 0
		for _, proj := range todo.Projects {
			if proj == "+project2" {
				count++
			}
		}
		if count != 1 {
			t.Errorf("AddProject() added duplicate project, found %d occurrences", count)
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.AddProject(999, "+work")
		if err == nil {
			t.Error("AddProject() expected error for invalid index, got nil")
		}
	})
}

func TestStore_RemoveContext(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("removes context from a todo", func(t *testing.T) {
		todo, err := store.RemoveContext(0, "@context1")
		if err != nil {
			t.Errorf("RemoveContext() error = %v, want nil", err)
		}
		if slices.Contains(todo.Contexts, "@context1") {
			t.Error("RemoveContext() did not remove @context1 context")
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.RemoveContext(999, "@context1")
		if err == nil {
			t.Error("RemoveContext() expected error for invalid index, got nil")
		}
	})
}

func TestStore_RemoveProject(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("removes project from a todo", func(t *testing.T) {
		todo, err := store.RemoveProject(0, "+project2")
		if err != nil {
			t.Errorf("RemoveProject() error = %v, want nil", err)
		}
		if slices.Contains(todo.Projects, "+project2") {
			t.Error("RemoveProject() did not remove +project2 project")
		}
	})

	t.Run("returns error for invalid index", func(t *testing.T) {
		_, err := store.RemoveProject(999, "+project2")
		if err == nil {
			t.Error("RemoveProject() expected error for invalid index, got nil")
		}
	})
}

func TestStore_Filter(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("filters todos with a combined filter", func(t *testing.T) {
		filter := Filter{
			Done:     "true",
			Priority: "",
			Project:  "+project1",
			Context:  "@context1",
		}
		filtered := store.Filter(filter)
		if len(filtered) != 1 {
			t.Errorf("Filter() returned %d todos, want 1", len(filtered))
		}
		if !filtered[0].Equals(NewTodo("x (C) test todo 3 +project1 @context1")) {
			t.Errorf("Filter() returned todo %v, want x (C) test todo 3 +project1 @context1", filtered[0].Text)
		}
	})
}

func TestStore_Search(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("searches todos by text", func(t *testing.T) {
		filtered := store.Search("test todo 1")
		if len(filtered) != 1 {
			t.Errorf("Search() returned %d todos, want 1", len(filtered))
		}
		if !filtered[0].Equals(NewTodo("(A) test todo 1 +project2 @context1")) {
			t.Errorf("Search() returned todo %v, want (A) test todo 1 +project2 @context1", filtered[0].Text)
		}
	})

	t.Run("returns empty list for non-matching query", func(t *testing.T) {
		filtered := store.Search("non-matching")
		if len(filtered) != 0 {
			t.Errorf("Search() returned %d todos, want 0", len(filtered))
		}
	})
}

func TestStore_Sort(t *testing.T) {
	tests := []struct {
		name     string
		sort     Sort
		expected []Todo
	}{
		{
			name: "sorts todos by text ascending with done items last",
			sort: NewDefaultSort(),
			expected: []Todo{
				NewTodo("(A) test todo 1 +project2 @context1"),
				NewTodo("(B) test todo 2 +project1 @context2"),
				NewTodo("x (C) test todo 3 +project1 @context1"),
			},
		},
		{
			name: "sorts todos by text descending with done items first",
			sort: Sort{Field: Text, Order: Descending},
			expected: []Todo{
				NewTodo("x (C) test todo 3 +project1 @context1"),
				NewTodo("(B) test todo 2 +project1 @context2"),
				NewTodo("(A) test todo 1 +project2 @context1"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := setupTestStore(t)

			// Sort the todos
			store.Sort(tt.sort)

			// Verify the sorted todos
			todos := store.ListAll()

			if len(todos) != len(tt.expected) {
				t.Errorf("Sort() returned %d todos, want %d", len(todos), len(tt.expected))
				return
			}

			for i := range todos {
				if !todos[i].Equals(tt.expected[i]) {
					t.Errorf("Sort() todo[%d] = %v, want %v", i, todos[i], tt.expected[i])
				}
			}
		})
	}
}

func TestStore_ListTodos(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("returns all todos that are not done", func(t *testing.T) {
		todos := store.ListTodos()
		if len(todos) != 2 {
			t.Errorf("ListTodos() returned %d todos, want 2", len(todos))
		}
	})
}

func TestStore_ListDone(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("returns only done todos", func(t *testing.T) {
		done := store.ListDone()
		if len(done) != 1 {
			t.Errorf("ListDone() returned %d todos, want 1", len(done))
		}
		if !done[0].Done {
			t.Error("ListDone() returned non-done todo")
		}
	})
}

func TestStore_ListProjects(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("returns unique sorted projects", func(t *testing.T) {
		projects := store.ListProjects()
		if len(projects) != 2 {
			t.Errorf("ListProjects() returned %d projects, want 2", len(projects))
		}
		if projects[0] != "+project1" || projects[1] != "+project2" {
			t.Errorf("ListProjects() returned projects in wrong order, got %v, want [+project1 +project2]", projects)
		}
	})
}

func TestStore_ListContexts(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("returns unique sorted contexts", func(t *testing.T) {
		contexts := store.ListContexts()
		if len(contexts) != 2 {
			t.Errorf("ListContexts() returned %d contexts, want 2", len(contexts))
		}
		if contexts[0] != "@context1" || contexts[1] != "@context2" {
			t.Errorf("ListContexts() returned contexts in wrong order, got %v, want [@context1 @context2]", contexts)
		}
	})
}

func TestStore_Save(t *testing.T) {
	t.Run("saves todos to buffer", func(t *testing.T) {
		var buf bytes.Buffer
		store := NewStore(nil, func(todos []Todo) error {
			buf.Reset()
			return WriteTodos(&buf, todos)
		})

		store.Add("Test todo 1")
		store.Add("Test todo 2")

		if err := store.Save(); err != nil {
			t.Errorf("Save() error = %v, want nil", err)
		}

		expected := "Test todo 1\nTest todo 2\n"
		if buf.String() != expected {
			t.Errorf("Save() wrote %q, want %q", buf.String(), expected)
		}
	})
}
