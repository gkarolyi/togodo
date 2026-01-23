package cmd

import (
	"sort"
	"strings"

	"github.com/gkarolyi/togodo/todotxtlib"
)

// ListconResult contains the result of listing contexts
type ListconResult struct {
	Contexts []string
}

// Listcon lists all contexts found in todos, optionally filtered by search terms
func Listcon(repo todotxtlib.TodoRepository, searchTerms []string) (ListconResult, error) {
	// Get all todos
	allTodos, err := repo.ListAll()
	if err != nil {
		return ListconResult{}, err
	}

	// Build unique context set
	contextSet := make(map[string]struct{})

	for _, todo := range allTodos {
		// Check if todo matches all search terms (AND logic)
		matches := true
		for _, term := range searchTerms {
			if !strings.Contains(todo.Text, term) {
				matches = false
				break
			}
		}

		if matches {
			// Add all contexts from this todo
			for _, context := range todo.Contexts {
				contextSet[context] = struct{}{}
			}
		}
	}

	// Convert to sorted slice
	contexts := make([]string, 0, len(contextSet))
	for context := range contextSet {
		contexts = append(contexts, context)
	}
	sort.Strings(contexts)

	return ListconResult{
		Contexts: contexts,
	}, nil
}
