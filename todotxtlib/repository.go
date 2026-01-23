package todotxtlib

import (
	"fmt"
	"sort"
)

// TodoRepository defines the interface for storing and manipulating Todos.
type TodoRepository interface {
	Add(todoText string) (Todo, error)
	Get(index int) (Todo, error)
	Remove(index int) (Todo, error)
	Update(index int, todo Todo) (Todo, error)
	ToggleDone(index int) (Todo, error)
	SetPriority(index int, priority string) (Todo, error)
	Filter(filter Filter) ([]Todo, error)
	Sort(sort *Sort)
	ListAll() ([]Todo, error)
	FindIndexByLineNumber(lineNumber int) int
	ListProjects() ([]string, error)
	ListContexts() ([]string, error)
	ArchiveDoneTodos(renumber bool) ([]Todo, error)
	Save() error
}

// FileRepository handles storing and manipulating Todos in a file.
type FileRepository struct {
	todos      []Todo
	reader     Reader
	writer     Writer
	maxLineNum int // Track the maximum line number to preserve gaps when writing
}

// NewFileRepository creates a new repository with custom reader and writer
func NewFileRepository(reader Reader, writer Writer) (TodoRepository, error) {
	todos, err := reader.Read()
	if err != nil {
		return nil, err
	}

	// Calculate max line number
	maxLineNum := 0
	for _, todo := range todos {
		if todo.LineNumber > maxLineNum {
			maxLineNum = todo.LineNumber
		}
	}

	return &FileRepository{
		todos:      todos,
		reader:     reader,
		writer:     writer,
		maxLineNum: maxLineNum,
	}, nil
}

// Add adds a todo to the repository
func (r *FileRepository) Add(todoText string) (Todo, error) {
	newTodo := NewTodo(todoText)
	// Assign the next available line number
	newTodo.LineNumber = len(r.todos) + 1
	r.todos = append(r.todos, newTodo)
	return newTodo, nil
}

// Get returns a todo at the given index
func (r *FileRepository) Get(index int) (Todo, error) {
	if index < 0 || index >= len(r.todos) {
		return Todo{}, fmt.Errorf("index out of bounds")
	}
	return r.todos[index], nil
}

// Remove removes a todo from the repository by marking it as deleted (empty text)
func (r *FileRepository) Remove(index int) (Todo, error) {
	if index < 0 || index >= len(r.todos) {
		return Todo{}, fmt.Errorf("index out of bounds")
	}
	todo := r.todos[index]

	// Mark as deleted by setting text to empty
	// This preserves the line number structure
	r.todos[index].Text = ""

	return todo, nil
}

// renumber assigns sequential line numbers to all todos
func (r *FileRepository) renumber() {
	for i := range r.todos {
		r.todos[i].LineNumber = i + 1
	}
}

// Update updates a todo in the repository
func (r *FileRepository) Update(index int, todo Todo) (Todo, error) {
	if index < 0 || index >= len(r.todos) {
		return Todo{}, fmt.Errorf("index out of bounds")
	}
	r.todos[index] = todo
	return todo, nil
}

// ToggleDone toggles the done status of a todo
func (r *FileRepository) ToggleDone(index int) (Todo, error) {
	if index < 0 || index >= len(r.todos) {
		return Todo{}, fmt.Errorf("index out of bounds")
	}
	r.todos[index].ToggleDone()
	return r.todos[index], nil
}

// SetPriority sets the priority of a todo
func (r *FileRepository) SetPriority(index int, priority string) (Todo, error) {
	if index < 0 || index >= len(r.todos) {
		return Todo{}, fmt.Errorf("index out of bounds")
	}
	r.todos[index].SetPriority(priority)
	return r.todos[index], nil
}

// Filter returns non-deleted todos that match all the specified criteria
func (r FileRepository) Filter(filter Filter) ([]Todo, error) {
	// Filter out deleted todos first
	active := make([]Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		if todo.Text != "" {
			active = append(active, todo)
		}
	}
	return filter.Apply(active), nil
}

// Sort sorts the todos in the repository according to the specified criteria
// Pass nil to use default sort
func (r *FileRepository) Sort(sort *Sort) {
	if sort == nil {
		defaultSort := NewDefaultSort()
		sort = &defaultSort
	}
	sort.Apply(r.todos)
}

// ListAll returns all non-deleted todos
func (r FileRepository) ListAll() ([]Todo, error) {
	result := make([]Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		if todo.Text != "" {
			result = append(result, todo)
		}
	}
	return result, nil
}

// FindIndexByLineNumber finds the array index of a todo with the given line number
// Returns -1 if not found
func (r FileRepository) FindIndexByLineNumber(lineNumber int) int {
	for i, todo := range r.todos {
		if todo.LineNumber == lineNumber {
			return i
		}
	}
	return -1
}

// ListProjects returns all unique projects from non-deleted todos sorted alphabetically
func (r FileRepository) ListProjects() ([]string, error) {
	projectMap := make(map[string]struct{})
	for _, todo := range r.todos {
		if todo.Text == "" {
			continue
		}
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

// ListContexts returns all unique contexts from non-deleted todos sorted alphabetically
func (r FileRepository) ListContexts() ([]string, error) {
	contextMap := make(map[string]struct{})
	for _, todo := range r.todos {
		if todo.Text == "" {
			continue
		}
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

// ArchiveDoneTodos removes all done todos from the list and returns them
// If renumber is true, renumbers remaining todos starting from 1
// If renumber is false, preserves line numbers (leaves gaps)
func (r *FileRepository) ArchiveDoneTodos(renumber bool) ([]Todo, error) {
	var archived []Todo
	var remaining []Todo

	for _, todo := range r.todos {
		// Skip already deleted (empty) todos
		if todo.Text == "" {
			continue
		}
		if todo.Done {
			archived = append(archived, todo)
		} else {
			remaining = append(remaining, todo)
		}
	}

	// Update the repository with only non-done todos
	r.todos = remaining

	// Optionally renumber remaining todos
	if renumber {
		for i := range r.todos {
			r.todos[i].LineNumber = i + 1
		}
	}

	return archived, nil
}

// Compact removes deleted (empty) todos and renumbers remaining todos
func (r *FileRepository) Compact() {
	// Filter out deleted todos
	active := make([]Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		if todo.Text != "" {
			active = append(active, todo)
		}
	}

	// Renumber
	for i := range active {
		active[i].LineNumber = i + 1
	}

	r.todos = active
}

// Save saves the todos using the configured writer
func (r *FileRepository) Save() error {
	return r.writer.Write(r.todos)
}
