package cmd

import (
	"sort"
	"strings"

	"github.com/gkarolyi/togodo/todotxtlib"
)

// ListprojResult contains the result of listing projects
type ListprojResult struct {
	Projects []string
}

// Listproj lists all projects found in todos, optionally filtered by search terms
func Listproj(repo todotxtlib.TodoRepository, searchTerms []string) (ListprojResult, error) {
	// Get all todos
	allTodos, err := repo.ListAll()
	if err != nil {
		return ListprojResult{}, err
	}

	// Build unique project set
	projectSet := make(map[string]struct{})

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
			// Add all projects from this todo
			for _, project := range todo.Projects {
				projectSet[project] = struct{}{}
			}
		}
	}

	// Convert to sorted slice
	projects := make([]string, 0, len(projectSet))
	for project := range projectSet {
		projects = append(projects, project)
	}
	sort.Strings(projects)

	return ListprojResult{
		Projects: projects,
	}, nil
}
