package todotxtlib

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFileStoreRejectsStaleSaveAndCanRefresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	assertNoError(t, WriteTodoFile(path, []Todo{NewTodo("Milk")}))
	stale, err := openStore(path)
	assertNoError(t, err)
	other, err := openStore(path)
	assertNoError(t, err)
	_, err = (&Service{store: other}).AddTodos([]string{"Eggs"})
	assertNoError(t, err)

	service := &Service{store: stale}
	_, err = service.AddTodos([]string{"Bread"})
	if !errors.Is(err, ErrFileChanged) {
		t.Fatalf("stale save returned %v, want ErrFileChanged", err)
	}
	content, err := os.ReadFile(path)
	assertNoError(t, err)
	if string(content) != "Eggs\nMilk\n" {
		t.Fatalf("stale save changed file to %q", content)
	}

	update, err := service.FileCheck()()
	assertNoError(t, err)
	if !service.ApplyFileUpdate(update) {
		t.Fatal("expected the external change to refresh the store")
	}
	_, err = service.AddTodos([]string{"Bread"})
	assertNoError(t, err)
	if service.ApplyFileUpdate(update) {
		t.Fatal("an old refresh replaced a newer save")
	}
	content, err = os.ReadFile(path)
	assertNoError(t, err)
	if string(content) != "Bread\nEggs\nMilk\n" {
		t.Fatalf("file after refresh and retry = %q", content)
	}
}

func TestServicePriorityRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	assertNoError(t, WriteTodoFile(path, []Todo{NewTodo("Milk")}))
	store, err := openStore(path)
	assertNoError(t, err)
	service := &Service{store: store}
	_, err = service.SetPriorities([]int{0}, "a")
	assertNoError(t, err)

	reloaded, err := openStore(path)
	assertNoError(t, err)
	if got := reloaded.ListAll()[0].Priority; got != "A" {
		t.Fatalf("reloaded priority = %q, want A", got)
	}
	if _, err := service.SetPriorities([]int{0}, "AA"); err == nil {
		t.Fatal("accepted a multi-letter priority")
	}
}

func TestStoreOwnsTodoData(t *testing.T) {
	input := []Todo{NewTodo("Milk +shopping @store")}
	store := newStore(input, func(todos []Todo) error {
		todos[0].Contexts[0] = "@changed"
		return nil
	})
	input[0].Projects[0] = "+changed"
	store.ListAll()[0].Contexts[0] = "@changed"
	store.Search("Milk")[0].Projects[0] = "+changed"
	updated, err := store.SetPriority(0, "A")
	assertNoError(t, err)
	updated.Projects[0] = "+changed"
	assertNoError(t, store.Save())

	want := NewTodo("(A) Milk +shopping @store")
	if got := store.ListAll()[0]; !got.Equals(want) {
		t.Fatalf("store todo = %#v, want %#v", got, want)
	}
}
