package todotxtlib

import (
	"bytes"
	"fmt"
	"slices"
	"sort"
)

// Store holds todos and knows how to save them.
type todoStore struct {
	todos []Todo
	save  func([]Todo) error
	path  string
	file  *fileSnapshot
}

// newStore creates a store with pre-loaded todos and an optional save function.
func newStore(todos []Todo, save func([]Todo) error) *todoStore {
	return &todoStore{todos: cloneTodos(todos), save: save}
}

func (s *todoStore) copy() *todoStore {
	working := *s
	working.todos = cloneTodos(s.todos)
	return &working
}

// openStore creates a store backed by a todo.txt file.
func openStore(path string) (*todoStore, error) {
	snapshot, err := readFileSnapshot(path)
	if err != nil {
		return nil, err
	}

	todos, err := ReadTodos(bytes.NewReader(snapshot.data))
	if err != nil {
		return nil, err
	}
	return &todoStore{todos: todos, path: path, file: &snapshot}, nil
}

func cloneTodo(todo Todo) Todo {
	todo.Projects = slices.Clone(todo.Projects)
	todo.Contexts = slices.Clone(todo.Contexts)
	return todo
}

func cloneTodos(todos []Todo) []Todo {
	result := slices.Clone(todos)
	for i, todo := range result {
		result[i] = cloneTodo(todo)
	}
	return result
}

func (s *todoStore) get(index int) (*Todo, error) {
	if index < 0 || index >= len(s.todos) {
		return nil, fmt.Errorf("index out of bounds")
	}
	return &s.todos[index], nil
}

// Add adds a todo to the store.
func (s *todoStore) Add(todoText string) Todo {
	newTodo := NewTodo(todoText)
	s.todos = append(s.todos, newTodo)
	return cloneTodo(newTodo)
}

// Remove removes a todo from the store.
func (s *todoStore) Remove(index int) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	removed := *todo
	s.todos = append(s.todos[:index], s.todos[index+1:]...)
	return removed, nil
}

// Update updates a todo in the store.
func (s *todoStore) Update(index int, todo Todo) (Todo, error) {
	current, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	*current = cloneTodo(todo)
	return cloneTodo(todo), nil
}

// ToggleDone toggles the done status of a todo.
func (s *todoStore) ToggleDone(index int) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.ToggleDone()
	return cloneTodo(*todo), nil
}

// SetPriority sets the priority of a todo.
func (s *todoStore) SetPriority(index int, priority string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.SetPriority(priority)
	return cloneTodo(*todo), nil
}

// SetContexts sets the contexts of a todo.
func (s *todoStore) SetContexts(index int, contexts []string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.SetContexts(contexts)
	return cloneTodo(*todo), nil
}

// SetProjects sets the projects of a todo.
func (s *todoStore) SetProjects(index int, projects []string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.SetProjects(projects)
	return cloneTodo(*todo), nil
}

// AddContext adds a context to a todo if it doesn't already exist.
func (s *todoStore) AddContext(index int, context string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.AddContext(context)
	return cloneTodo(*todo), nil
}

// AddProject adds a project to a todo if it doesn't already exist.
func (s *todoStore) AddProject(index int, project string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.AddProject(project)
	return cloneTodo(*todo), nil
}

// RemoveContext removes a context from a todo.
func (s *todoStore) RemoveContext(index int, context string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.RemoveContext(context)
	return cloneTodo(*todo), nil
}

// RemoveProject removes a project from a todo.
func (s *todoStore) RemoveProject(index int, project string) (Todo, error) {
	todo, err := s.get(index)
	if err != nil {
		return Todo{}, err
	}

	todo.RemoveProject(project)
	return cloneTodo(*todo), nil
}

// Filter returns todos that match all the specified criteria.
func (s *todoStore) Filter(filter Filter) []Todo {
	return cloneTodos(filter.Apply(s.todos))
}

// Search returns todos that match the search query. If the query is empty, it returns all todos.
func (s *todoStore) Search(query string) []Todo {
	if query == "" {
		return s.ListAll()
	}

	filter := Filter{Text: query}
	return s.Filter(filter)
}

// Sort sorts the todos in the store according to the specified criteria.
func (s *todoStore) Sort(sort Sort) {
	sort.Apply(s.todos)
}

// SortDefault sorts the todos in the store in default order, with done todos at the bottom.
func (s *todoStore) SortDefault() {
	NewDefaultSort().Apply(s.todos)
}

// ListAll returns all todos.
func (s *todoStore) ListAll() []Todo {
	return cloneTodos(s.todos)
}

// ListTodos returns all todos that are not done.
func (s *todoStore) ListTodos() []Todo {
	notDone := []Todo{}
	for _, todo := range s.todos {
		if !todo.Done {
			notDone = append(notDone, cloneTodo(todo))
		}
	}
	return notDone
}

// ListDone returns all done todos.
func (s *todoStore) ListDone() []Todo {
	done := []Todo{}
	for _, todo := range s.todos {
		if todo.Done {
			done = append(done, cloneTodo(todo))
		}
	}
	return done
}

// ListProjects returns all unique projects sorted alphabetically.
func (s *todoStore) ListProjects() []string {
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
	return projects
}

// ListContexts returns all unique contexts sorted alphabetically.
func (s *todoStore) ListContexts() []string {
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
	return contexts
}

// Save saves the todos using the configured save function.
func (s *todoStore) Save() error {
	if s.file != nil {
		return s.saveFile()
	}
	if s.save == nil {
		return nil
	}
	return s.save(cloneTodos(s.todos))
}

// WriteToString returns the todos as a string representation.
func (s *todoStore) WriteToString() string {
	var buffer bytes.Buffer
	// Writing to a bytes.Buffer cannot return an error.
	_ = WriteTodos(&buffer, s.todos)
	return buffer.String()
}
