package cmd

import (
	"fmt"

	"github.com/gkarolyi/togodo/todotxtlib"
)

// DoResult contains the result of a Do operation
type DoResult struct {
	MarkedTodos   []todotxtlib.Todo
	ArchivedTodos []todotxtlib.Todo
}

// Do marks todos as done at the given indices (0-based) and optionally archives them
func Do(repo todotxtlib.TodoRepository, indices []int, autoArchive bool) (DoResult, error) {
	// STEP 1: Validate all indices and check if already done
	allTodos, err := repo.ListAll()
	if err != nil {
		return DoResult{}, fmt.Errorf("failed to list todos: %w", err)
	}

	for _, index := range indices {
		if index < 0 || index >= len(allTodos) {
			return DoResult{}, fmt.Errorf("invalid index: %d", index)
		}
		// Check if already done
		if allTodos[index].Done {
			return DoResult{}, fmt.Errorf("TODO: %d is already marked done.", allTodos[index].LineNumber)
		}
	}

	// STEP 2: All indices are valid and not done, proceed with marking as done
	markedTodos := make([]todotxtlib.Todo, 0, len(indices))

	for _, index := range indices {
		todo, err := repo.ToggleDone(index)
		if err != nil {
			return DoResult{}, fmt.Errorf("failed to mark todo at index %d: %w", index, err)
		}
		markedTodos = append(markedTodos, todo)
	}

	// STEP 3: Archive if requested
	var archivedTodos []todotxtlib.Todo
	if autoArchive {
		// Preserve line numbers when auto-archiving from do command
		archivedTodos, err = repo.ArchiveDoneTodos(false)
		if err != nil {
			return DoResult{}, fmt.Errorf("failed to archive: %w", err)
		}
	}

	// STEP 4: Save changes
	if err := repo.Save(); err != nil {
		return DoResult{}, fmt.Errorf("failed to save: %w", err)
	}

	return DoResult{
		MarkedTodos:   markedTodos,
		ArchivedTodos: archivedTodos,
	}, nil
}
