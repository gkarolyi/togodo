package todotxtlib

import (
	"fmt"
	"io"
	"os"
)

// WriteTodoFile overwrites path with todos in todo.txt format.
func WriteTodoFile(path string, todos []Todo) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	return WriteTodos(file, todos)
}

// WriteTodos writes todos to w in todo.txt format.
func WriteTodos(w io.Writer, todos []Todo) error {
	for _, todo := range todos {
		if _, err := fmt.Fprintln(w, todo.Text); err != nil {
			return err
		}
	}
	return nil
}
