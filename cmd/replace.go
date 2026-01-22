package cmd

import (
	"fmt"
	"strings"

	"github.com/gkarolyi/togodo/todotxtlib"
)

// ReplaceResult contains the result of a Replace operation
type ReplaceResult struct {
	OldTodo    todotxtlib.Todo
	NewTodo    todotxtlib.Todo
	LineNumber int
}

// Replace replaces the entire text of a todo at the given index
func Replace(repo todotxtlib.TodoRepository, index int, newText string) (ReplaceResult, error) {
	// Get existing todo
	oldTodo, err := repo.Get(index)
	if err != nil {
		return ReplaceResult{}, fmt.Errorf("failed to get todo: %w", err)
	}

	// Create new todo with replaced text
	newTodo := todotxtlib.NewTodo(newText)

	// Preserve priority from old todo if new text doesn't have one
	if newTodo.Priority == "" && oldTodo.Priority != "" {
		newTodo.SetPriority(oldTodo.Priority)
	}

	// Preserve creation date from old todo if new text doesn't have one
	if newTodo.CreationDate == "" && oldTodo.CreationDate != "" {
		newTodo.CreationDate = oldTodo.CreationDate
		// Reconstruct text with preserved creation date
		// Format depends on whether there's a priority
		if newTodo.Priority != "" {
			// (priority) date text
			newTodo.Text = "(" + newTodo.Priority + ") " + oldTodo.CreationDate + " " + stripPriorityAndDate(newText)
		} else {
			// date text
			newTodo.Text = oldTodo.CreationDate + " " + stripPriorityAndDate(newText)
		}
	}

	// Preserve the line number from the old todo
	newTodo.LineNumber = oldTodo.LineNumber

	// Update in repository
	updated, err := repo.Update(index, newTodo)
	if err != nil {
		return ReplaceResult{}, fmt.Errorf("failed to update todo: %w", err)
	}

	// Save
	if err := repo.Save(); err != nil {
		return ReplaceResult{}, fmt.Errorf("failed to save: %w", err)
	}

	return ReplaceResult{
		OldTodo:    oldTodo,
		NewTodo:    updated,
		LineNumber: index + 1, // Convert to 1-based
	}, nil
}

// stripPriorityAndDate removes priority and date from the beginning of text
func stripPriorityAndDate(text string) string {
	// This is a simplified version - the NewTodo parsing already handles this
	// We just need to get the text without priority and date
	todo := todotxtlib.NewTodo(text)
	result := text

	// Remove priority if present
	if todo.Priority != "" {
		result = strings.TrimPrefix(result, "("+todo.Priority+") ")
		result = strings.TrimSpace(result)
	}

	// Remove creation date if present
	if todo.CreationDate != "" {
		result = strings.TrimPrefix(result, todo.CreationDate)
		result = strings.TrimSpace(result)
	}

	return result
}
