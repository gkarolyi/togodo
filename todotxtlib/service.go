package todotxtlib

import "fmt"

// TodoService provides high-level operations for managing todos.
type TodoService interface {
	AddTodos(texts []string) ([]Todo, error)
	ToggleTodos(indices []int) ([]Todo, error)
	SetPriorities(indices []int, priority string) ([]Todo, error)
	RemoveDoneTodos() ([]Todo, error)
	SearchTodos(query string) ([]Todo, error)
}

// DefaultTodoService implements TodoService using a Store.
type DefaultTodoService struct {
	store *Store
}

// NewTodoService creates a new TodoService with the given store.
func NewTodoService(store *Store) TodoService {
	return &DefaultTodoService{store: store}
}

// AddTodos adds multiple todos, sorts the list, and saves. It returns the added todos.
func (s *DefaultTodoService) AddTodos(texts []string) ([]Todo, error) {
	addedTodos := make([]Todo, 0, len(texts))
	for _, text := range texts {
		todo, err := s.store.Add(text)
		if err != nil {
			return nil, fmt.Errorf("failed to add todo: %w", err)
		}
		addedTodos = append(addedTodos, todo)
	}

	s.store.SortDefault()
	if err := s.store.Save(); err != nil {
		return nil, fmt.Errorf("failed to save todos: %w", err)
	}

	return addedTodos, nil
}

// ToggleTodos toggles the done status of todos at the given indices (0-based). It returns the toggled todos.
func (s *DefaultTodoService) ToggleTodos(indices []int) ([]Todo, error) {
	toggledTodos := make([]Todo, 0, len(indices))
	for _, index := range indices {
		todo, err := s.store.ToggleDone(index)
		if err != nil {
			return nil, fmt.Errorf("failed to toggle todo at index %d: %w", index, err)
		}
		toggledTodos = append(toggledTodos, todo)
	}

	s.store.SortDefault()
	if err := s.store.Save(); err != nil {
		return nil, fmt.Errorf("failed to save todos: %w", err)
	}

	return toggledTodos, nil
}

// SetPriorities sets the priority for todos at the given indices (0-based). It does not sort, preserving user order.
func (s *DefaultTodoService) SetPriorities(indices []int, priority string) ([]Todo, error) {
	updatedTodos := make([]Todo, 0, len(indices))
	for _, index := range indices {
		todo, err := s.store.SetPriority(index, priority)
		if err != nil {
			return nil, fmt.Errorf("failed to set priority for todo at index %d: %w", index, err)
		}
		updatedTodos = append(updatedTodos, todo)
	}

	if err := s.store.Save(); err != nil {
		return nil, fmt.Errorf("failed to save todos: %w", err)
	}

	return updatedTodos, nil
}

// RemoveDoneTodos removes all completed todos and returns the removed todos.
func (s *DefaultTodoService) RemoveDoneTodos() ([]Todo, error) {
	doneTodos, err := s.store.ListDone()
	if err != nil {
		return nil, fmt.Errorf("failed to list done todos: %w", err)
	}

	allTodos, err := s.store.ListAll()
	if err != nil {
		return nil, fmt.Errorf("failed to list all todos: %w", err)
	}

	for i := len(allTodos) - 1; i >= 0; i-- {
		if allTodos[i].Done {
			if _, err := s.store.Remove(i); err != nil {
				return nil, fmt.Errorf("failed to remove todo at index %d: %w", i, err)
			}
		}
	}

	s.store.SortDefault()
	if err := s.store.Save(); err != nil {
		return nil, fmt.Errorf("failed to save todos: %w", err)
	}

	return doneTodos, nil
}

// SearchTodos searches for todos matching the given query.
func (s *DefaultTodoService) SearchTodos(query string) ([]Todo, error) {
	return s.store.Search(query)
}
