package cmd

import (
	"regexp"
	"sort"
	"strings"

	"github.com/gkarolyi/togodo/todotxtlib"
)

// ListpriResult contains the result of a Listpri operation
type ListpriResult struct {
	Todos       []todotxtlib.Todo
	LineNumbers []int
	Priority    string
	TotalCount  int
}

// parsePriorityPattern parses a priority pattern and returns a map of priorities to match
// Supports: single letter "A", range "A-C", concatenation "CX", mixed "ABR-Y"
// Returns nil if pattern is not valid (e.g., "A-" without end letter)
func parsePriorityPattern(pattern string) map[string]bool {
	priorities := make(map[string]bool)
	pattern = strings.ToUpper(pattern)

	// Check for ranges (A-C pattern) - must have both start and end
	rangeRe := regexp.MustCompile(`([A-Z])-([A-Z])`)
	pattern = rangeRe.ReplaceAllStringFunc(pattern, func(match string) string {
		matches := rangeRe.FindStringSubmatch(match)
		start := matches[1][0]
		end := matches[2][0]
		// Add all priorities in range
		for p := start; p <= end; p++ {
			priorities[string(p)] = true
		}
		return ""
	})

	// Add remaining single letters
	for _, ch := range pattern {
		if ch >= 'A' && ch <= 'Z' {
			priorities[string(ch)] = true
		}
	}

	return priorities
}

// isPriorityPattern checks if a string looks like a priority pattern
// Valid patterns: single letters or ranges with both start and end (A-C)
// Invalid patterns: incomplete ranges (A-), or containing other characters
func isPriorityPattern(s string) bool {
	// Check for incomplete range (letter-hyphen at end)
	if regexp.MustCompile(`[A-Za-z]-$`).MatchString(s) {
		return false
	}
	// Priority patterns contain only A-Z and complete ranges
	priorityRe := regexp.MustCompile(`^[A-Za-z](-[A-Za-z]|[A-Za-z])*$`)
	return priorityRe.MatchString(s)
}

// Listpri lists todos with a specific priority and optional text search
func Listpri(repo todotxtlib.TodoRepository, args []string) (ListpriResult, error) {
	// Get all todos
	allTodos, err := repo.ListAll()
	if err != nil {
		return ListpriResult{}, err
	}

	// Parse arguments
	var priorityPattern string
	var searchTerms []string

	if len(args) > 0 {
		// Check if first arg is a priority pattern or text search
		if isPriorityPattern(args[0]) {
			priorityPattern = args[0]
			searchTerms = args[1:] // Remaining args are text search
		} else {
			// First arg is text search, no priority filter
			searchTerms = args
		}
	}

	// Parse priority pattern into set of priorities to match
	var priorityFilter map[string]bool
	if priorityPattern != "" {
		priorityFilter = parsePriorityPattern(priorityPattern)
	}

	// Filter by priority and text search
	var filtered []todotxtlib.Todo
	var lineNumbers []int
	for _, todo := range allTodos {
		if !todo.Done && todo.Priority != "" {
			// Check priority filter
			if priorityFilter != nil && !priorityFilter[todo.Priority] {
				continue
			}

			// Check text search (AND logic for multiple terms)
			matchesSearch := true
			for _, term := range searchTerms {
				if !strings.Contains(todo.Text, term) {
					matchesSearch = false
					break
				}
			}
			if !matchesSearch {
				continue
			}

			filtered = append(filtered, todo)
			lineNumbers = append(lineNumbers, todo.LineNumber)
		}
	}

	// Sort by priority, then by text (alphabetically)
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Priority != filtered[j].Priority {
			return filtered[i].Priority < filtered[j].Priority
		}
		return filtered[i].Text < filtered[j].Text
	})

	// Update lineNumbers to match sorted order
	sortedLineNumbers := make([]int, len(filtered))
	for i, todo := range filtered {
		sortedLineNumbers[i] = todo.LineNumber
	}

	return ListpriResult{
		Todos:       filtered,
		LineNumbers: sortedLineNumbers,
		Priority:    priorityPattern,
		TotalCount:  len(allTodos),
	}, nil
}
