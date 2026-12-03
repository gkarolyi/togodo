package todotxtlib

import (
	"io"
	"os"
	"strings"
)

// ReadTodoFile reads todo.txt content from path. A missing file is treated as an empty list.
func ReadTodoFile(path string) ([]Todo, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return []Todo{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ReadTodos(file)
}

// ReadTodos reads todo.txt content from r.
func ReadTodos(r io.Reader) ([]Todo, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	todos := make([]Todo, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			todos = append(todos, NewTodo(line))
		}
	}

	return todos, nil
}
