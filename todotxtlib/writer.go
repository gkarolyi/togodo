package todotxtlib

import (
	"bytes"
	"io"
	"os"
)

// Writer handles writing Todo structs to an output destination
type Writer interface {
	Write(todos []Todo) error
}

// NewFileWriter returns a new FileWriter that writes to the specified file
func NewFileWriter(path string) Writer {
	return &fileWriter{
		path: path,
	}
}

// fileWriter is a Writer that writes Todo structs to a file
type fileWriter struct {
	path string
}

// Write writes the given todos to the file, preserving line numbers by writing blank lines for deleted todos
func (w *fileWriter) Write(todos []Todo) error {
	file, err := os.OpenFile(w.path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Check if todos have line numbers set (for line number preservation)
	hasLineNumbers := false
	for _, todo := range todos {
		if todo.LineNumber > 0 {
			hasLineNumbers = true
			break
		}
	}

	// If no line numbers are set, write sequentially
	if !hasLineNumbers {
		for _, todo := range todos {
			if _, err := file.WriteString(todo.Text + "\n"); err != nil {
				return err
			}
		}
		return nil
	}

	// Line numbers are set - preserve them with gaps
	// Find the maximum line number to know how many lines to write
	maxLineNum := 0
	for _, todo := range todos {
		if todo.LineNumber > maxLineNum {
			maxLineNum = todo.LineNumber
		}
	}

	// Create a map of line number -> todo for quick lookup
	todoMap := make(map[int]Todo)
	for _, todo := range todos {
		todoMap[todo.LineNumber] = todo
	}

	// Write todos in line number order, with blank lines for gaps/deleted todos
	for lineNum := 1; lineNum <= maxLineNum; lineNum++ {
		if todo, exists := todoMap[lineNum]; exists {
			if todo.Text == "" {
				// Deleted todo - write blank line
				if _, err := file.WriteString("\n"); err != nil {
					return err
				}
			} else {
				// Active todo - write text
				if _, err := file.WriteString(todo.Text + "\n"); err != nil {
					return err
				}
			}
		} else {
			// Gap in line numbers - write blank line
			if _, err := file.WriteString("\n"); err != nil {
				return err
			}
		}
	}

	return nil
}

// NewBufferWriter returns a new Writer that writes to an io.Writer
func NewBufferWriter(w io.Writer) Writer {
	return &bufferWriter{
		writer: w,
	}
}

// bufferWriter is a Writer that writes Todo structs to an io.Writer
type bufferWriter struct {
	writer io.Writer
}

// Write writes the given todos to the io.Writer
// Note: BufferWriter always writes sequentially without line number preservation
func (w *bufferWriter) Write(todos []Todo) error {
	// If the writer is a *bytes.Buffer, reset it to avoid appending
	if buf, ok := w.writer.(*bytes.Buffer); ok {
		buf.Reset()
	}

	for _, todo := range todos {
		if _, err := w.writer.Write([]byte(todo.Text + "\n")); err != nil {
			return err
		}
	}
	return nil
}
