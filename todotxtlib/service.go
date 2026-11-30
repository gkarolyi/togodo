package todotxtlib

import (
	"fmt"
	"slices"
)

// Service provides high-level operations for managing todos.
type Service struct {
	store *Store
}

// NewService creates a new Service with the given store.
func NewService(store *Store) *Service {
	return &Service{store: store}
}

// AddTodos adds multiple todos, sorts the list, and saves. It returns the added todos.
func (s *Service) AddTodos(texts []string) ([]Todo, error) {
	working := s.workingStore()
	addedTodos := make([]Todo, 0, len(texts))
	for _, text := range texts {
		todo := working.Add(text)
		addedTodos = append(addedTodos, todo)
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
	toggledTodos := make([]Todo, 0, len(indices))
	for _, index := range indices {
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
	for index, todo := range s.store.ListAll() {
		if filter.matches(todo) {
			todo.Projects = slices.Clone(todo.Projects)
			todo.Contexts = slices.Clone(todo.Contexts)
			results = append(results, SearchResult{Todo: todo, Index: index})
		}
	}
	return results
}

func (s *Service) workingStore() *Store {
	return NewStore(s.store.todos, s.store.save)
}

func (s *Service) commit(working *Store) error {
	if err := working.Save(); err != nil {
		return fmt.Errorf("failed to save todos: %w", err)
	}
	s.store.todos = working.todos
	return nil
}
