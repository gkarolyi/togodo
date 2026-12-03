package todotxtlib

import (
	"fmt"
	"strings"
)

// Service provides high-level operations for managing todos.
type Service struct {
	store *todoStore
}

// NewService creates a service with initial todos and an optional save callback.
func NewService(todos []Todo, save func([]Todo) error) *Service {
	return &Service{store: newStore(todos, save)}
}

// OpenService opens a service backed by a todo.txt file.
func OpenService(path string) (*Service, error) {
	store, err := openStore(path)
	if err != nil {
		return nil, err
	}
	return &Service{store: store}, nil
}

// AddTodos adds one todo per nonblank line, sorts the list, and saves.
func (s *Service) AddTodos(texts []string) ([]Todo, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	working := s.workingStore()
	addedTodos := make([]Todo, 0, len(texts))
	for _, text := range texts {
		for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			if strings.TrimSpace(line) != "" {
				addedTodos = append(addedTodos, working.Add(line))
			}
		}
	}
	if len(addedTodos) == 0 {
		return nil, fmt.Errorf("provide at least one nonblank todo")
	}

	working.SortDefault()
	if err := s.commit(working); err != nil {
		return nil, err
	}

	return addedTodos, nil
}

// ToggleTodos toggles the done status of todos at the given indices (0-based). It returns the toggled todos.
func (s *Service) ToggleTodos(indices []int) ([]Todo, error) {
	working := s.workingStore()
	seen := make(map[int]struct{}, len(indices))
	toggledTodos := make([]Todo, 0, len(indices))
	for _, index := range indices {
		if _, duplicate := seen[index]; duplicate {
			return nil, fmt.Errorf("todo number %d appears more than once", index+1)
		}
		seen[index] = struct{}{}
		todo, err := working.ToggleDone(index)
		if err != nil {
			return nil, fmt.Errorf("failed to toggle todo at index %d: %w", index, err)
		}
		toggledTodos = append(toggledTodos, todo)
	}

	working.SortDefault()
	if err := s.commit(working); err != nil {
		return nil, err
	}

	return toggledTodos, nil
}

// SetPriorities sets the priority for todos at the given indices (0-based). It does not sort, preserving user order.
func (s *Service) SetPriorities(indices []int, priority string) ([]Todo, error) {
	priority = strings.ToUpper(priority)
	if priority != "" && (len(priority) != 1 || priority[0] < 'A' || priority[0] > 'Z') {
		return nil, fmt.Errorf("priority must be a single letter from A to Z")
	}
	working := s.workingStore()
	updatedTodos := make([]Todo, 0, len(indices))
	for _, index := range indices {
		todo, err := working.SetPriority(index, priority)
		if err != nil {
			return nil, fmt.Errorf("failed to set priority for todo at index %d: %w", index, err)
		}
		updatedTodos = append(updatedTodos, todo)
	}

	if err := s.commit(working); err != nil {
		return nil, err
	}

	return updatedTodos, nil
}

// RemoveDoneTodos removes all completed todos and returns the removed todos.
func (s *Service) RemoveDoneTodos() ([]Todo, error) {
	working := s.workingStore()
	doneTodos := working.ListDone()

	allTodos := working.ListAll()

	for i := len(allTodos) - 1; i >= 0; i-- {
		if allTodos[i].Done {
			if _, err := working.Remove(i); err != nil {
				return nil, fmt.Errorf("failed to remove todo at index %d: %w", i, err)
			}
		}
	}

	working.SortDefault()
	if err := s.commit(working); err != nil {
		return nil, err
	}

	return doneTodos, nil
}

// SearchResult identifies a todo by its position in the current store.
type SearchResult struct {
	Todo
	Index int
}

// SearchTodos returns matching todos with their zero-based store indices.
func (s *Service) SearchTodos(query string) []SearchResult {
	filter := Filter{Text: query}
	var results []SearchResult
	for index, todo := range s.store.todos {
		if filter.matches(todo) {
			results = append(results, SearchResult{Todo: cloneTodo(todo), Index: index})
		}
	}
	return results
}

func (s *Service) workingStore() *todoStore {
	return s.store.copy()
}

func (s *Service) commit(working *todoStore) error {
	if err := working.Save(); err != nil {
		return fmt.Errorf("failed to save todos: %w", err)
	}
	*s.store = *working
	return nil
}
