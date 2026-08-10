package todotxtlib

import (
	"bytes"
	"fmt"
	"sort"
)

// Store holds todos and knows how to save them.
type Store struct {
	todos []Todo
	save  func([]Todo) error
}

// NewStore creates a store with pre-loaded todos and an optional save function.
func NewStore(todos []Todo, save func([]Todo) error) *Store {
	return &Store{todos: append([]Todo(nil), todos...), save: save}
}

// NewFileStore creates a store backed by a todo.txt file.
func NewFileStore(path string) (*Store, error) {
	todos, err := ReadTodoFile(path)
	if err != nil {
		return nil, err
	}

	return NewStore(todos, func(todos []Todo) error {
		return WriteTodoFile(path, todos)
	}), nil
}

func (s *Store) get(index int) (*Todo, error) {
	if index < 0 || index >= len(s.todos) {
		return nil, fmt.Errorf("index out of bounds")
	}
	return &s.todos[index], nil
}

// Add adds a todo to the store.
func (s *Store) Add(todoText string) (Todo, error) {
	newTodo := NewTodo(todoText)
	s.todos = append(s.todos, newTodo)
	return newTodo, nil
}

// Remove removes a todo from the store.
func (s *Store) Remove(index int) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	removed := *todo
	s.todos = append(s.todos[:index], s.todos[index+1:]...)
	return removed, nil
}

// Update updates a todo in the store.
func (s *Store) Update(index int, todo Todo) (Todo, error) {
	current, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	*current = todo
	return todo, nil
}

// ToggleDone toggles the done status of a todo.
func (s *Store) ToggleDone(index int) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.ToggleDone()
	return *todo, nil
}

// SetPriority sets the priority of a todo.
func (s *Store) SetPriority(index int, priority string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.SetPriority(priority)
	return *todo, nil
}

// SetContexts sets the contexts of a todo.
func (s *Store) SetContexts(index int, contexts []string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.SetContexts(contexts)
	return *todo, nil
}

// SetProjects sets the projects of a todo.
func (s *Store) SetProjects(index int, projects []string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.SetProjects(projects)
	return *todo, nil
}

// AddContext adds a context to a todo if it doesn't already exist.
func (s *Store) AddContext(index int, context string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.AddContext(context)
	return *todo, nil
}

// AddProject adds a project to a todo if it doesn't already exist.
func (s *Store) AddProject(index int, project string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.AddProject(project)
	return *todo, nil
}

// RemoveContext removes a context from a todo.
func (s *Store) RemoveContext(index int, context string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.RemoveContext(context)
	return *todo, nil
}

// RemoveProject removes a project from a todo.
func (s *Store) RemoveProject(index int, project string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.RemoveProject(project)
	return *todo, nil
}

// Filter returns todos that match all the specified criteria.
func (s *Store) Filter(filter Filter) ([]Todo, error) {
	return filter.Apply(s.todos), nil
}

// Search returns todos that match the search query. If the query is empty, it returns all todos.
func (s *Store) Search(query string) ([]Todo, error) {
	if query == "" {
		return s.ListAll()
	}

	filter := Filter{Text: query}
	return filter.Apply(s.todos), nil
}

// Sort sorts the todos in the store according to the specified criteria.
func (s *Store) Sort(sort Sort) {
	sort.Apply(s.todos)
}

// SortDefault sorts the todos in the store in default order, with done todos at the bottom.
func (s *Store) SortDefault() {
	NewDefaultSort().Apply(s.todos)
}

// ListAll returns all todos.
func (s *Store) ListAll() ([]Todo, error) {
	return s.todos, nil
}

// ListTodos returns all todos that are not done.
func (s *Store) ListTodos() ([]Todo, error) {
	notDone := []Todo{}
	for _, todo := range s.todos {
		if !todo.Done {
			notDone = append(notDone, todo)
		}
	}
	return notDone, nil
}

// ListDone returns all done todos.
func (s *Store) ListDone() ([]Todo, error) {
	done := []Todo{}
	for _, todo := range s.todos {
		if todo.Done {
			done = append(done, todo)
		}
	}
	return done, nil
}

// ListProjects returns all unique projects sorted alphabetically.
func (s *Store) ListProjects() ([]string, error) {
	projectMap := make(map[string]struct{})
	for _, todo := range s.todos {
		for _, project := range todo.Projects {
			projectMap[project] = struct{}{}
		}
	}

	projects := make([]string, 0, len(projectMap))
	for project := range projectMap {
		projects = append(projects, project)
	}

	sort.Strings(projects)
	return projects, nil
}

// ListContexts returns all unique contexts sorted alphabetically.
func (s *Store) ListContexts() ([]string, error) {
	contextMap := make(map[string]struct{})
	for _, todo := range s.todos {
		for _, context := range todo.Contexts {
			contextMap[context] = struct{}{}
		}
	}

	contexts := make([]string, 0, len(contextMap))
	for context := range contextMap {
		contexts = append(contexts, context)
	}

	sort.Strings(contexts)
	return contexts, nil
}

// Save saves the todos using the configured save function.
func (s *Store) Save() error {
	if s.save == nil {
		return nil
	}
	return s.save(s.todos)
}

// WriteToString returns the todos as a string representation.
func (s *Store) WriteToString() (string, error) {
	var buffer bytes.Buffer
	if err := WriteTodos(&buffer, s.todos); err != nil {
		return "", err
	}
	return buffer.String(), nil
}
