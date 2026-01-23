package cmd

import (
	"fmt"
	"regexp"

	"github.com/gkarolyi/togodo/todotxtlib"
)

// PrependResult contains the result of a Prepend operation
type PrependResult struct {
	Todo       todotxtlib.Todo
	LineNumber int
}

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} `)

// Prepend prepends text to a todo, preserving priority and creation date
func Prepend(repo todotxtlib.TodoRepository, index int, text string) (PrependResult, error) {
	// Get existing todo
	todo, err := repo.Get(index)
	if err != nil {
		return PrependResult{}, fmt.Errorf("failed to get todo: %w", err)
	}

	// Build new text preserving priority and creation date
	todoText := todo.Text
	var newText string
	remaining := todoText

	// Step 1: Extract and preserve priority if present
	var priorityPrefix string
	if len(remaining) >= 4 && remaining[0] == '(' && remaining[2] == ')' && remaining[3] == ' ' {
		// Has priority like "(A) "
		priorityPrefix = remaining[0:4]
		remaining = remaining[4:]
	}

	// Step 2: Extract and preserve creation date if present
	var datePrefix string
	if datePattern.MatchString(remaining) {
		// Has creation date like "2009-02-13 "
		dateMatch := datePattern.FindString(remaining)
		datePrefix = dateMatch
		remaining = remaining[len(dateMatch):]
	}

	// Step 3: Build new text with prepended text after priority and date
	newText = priorityPrefix + datePrefix + text + " " + remaining

	// Create updated todo
	updatedTodo := todotxtlib.NewTodo(newText)
	// Preserve the line number from the old todo
	updatedTodo.LineNumber = todo.LineNumber

	// Update in repository
	updated, err := repo.Update(index, updatedTodo)
	if err != nil {
		return PrependResult{}, fmt.Errorf("failed to update todo: %w", err)
	}

	// Save
	if err := repo.Save(); err != nil {
		return PrependResult{}, fmt.Errorf("failed to save: %w", err)
	}

	return PrependResult{
		Todo:       updated,
		LineNumber: updated.LineNumber,
	}, nil
}
