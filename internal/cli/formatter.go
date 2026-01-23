package cli

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/gkarolyi/togodo/todotxtlib"
)

// TodoFormatter defines the interface for formatting todos
type TodoFormatter interface {
	Format(todo todotxtlib.Todo) string
	FormatList(todos []todotxtlib.Todo) []string
}

// LipglossFormatter implements TodoFormatter using lipgloss for styling
type LipglossFormatter struct {
	projectStyle    lipgloss.Style
	contextStyle    lipgloss.Style
	doneStyle       lipgloss.Style
	priorityStyle   map[string]lipgloss.Style
	tagStyle        lipgloss.Style
	lineNumberStyle lipgloss.Style
}

// NewLipglossFormatter creates a new LipglossFormatter with default styles
func NewLipglossFormatter() *LipglossFormatter {
	return &LipglossFormatter{
		projectStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4")),
		contextStyle: lipgloss.NewStyle().
			Italic(true).
			Foreground(lipgloss.Color("#04B575")),
		doneStyle: lipgloss.NewStyle().
			Strikethrough(true).
			Foreground(lipgloss.Color("#7F98AF")),
		priorityStyle: map[string]lipgloss.Style{
			"A": lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#D40B23")),
			"B": lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FF6700")),
			"C": lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#0FFF95")),
		},
		tagStyle: lipgloss.NewStyle().
			Underline(true).
			Foreground(lipgloss.Color("#96C5B0")),
		lineNumberStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7F98AF")),
	}
}

// Format implements TodoFormatter for LipglossFormatter
func (f *LipglossFormatter) Format(todo todotxtlib.Todo) string {
	// For done tasks, just apply strikethrough to the whole text
	if todo.Done {
		return f.doneStyle.Render(todo.Text)
	}

	// For active tasks, we need to preserve spacing while applying styles
	var builder strings.Builder
	stdStyle := f.priorityStyle[todo.Priority]

	// Split on spaces but keep track of spacing
	runes := []rune(todo.Text)
	wordStart := 0
	inWord := false

	for i, r := range runes {
		if r == ' ' || r == '\t' {
			if inWord {
				// End of word - apply styling
				word := string(runes[wordStart:i])
				if isProject(word) {
					builder.WriteString(f.projectStyle.Render(word))
				} else if isContext(word) {
					builder.WriteString(f.contextStyle.Render(word))
				} else if isTag(word) {
					builder.WriteString(f.tagStyle.Render(word))
				} else {
					builder.WriteString(stdStyle.Render(word))
				}
				inWord = false
			}
			// Add the whitespace character (preserves multiple spaces)
			builder.WriteRune(r)
		} else {
			if !inWord {
				// Start of new word
				wordStart = i
				inWord = true
			}
		}
	}

	// Handle last word if text doesn't end with space
	if inWord {
		word := string(runes[wordStart:])
		if isProject(word) {
			builder.WriteString(f.projectStyle.Render(word))
		} else if isContext(word) {
			builder.WriteString(f.contextStyle.Render(word))
		} else if isTag(word) {
			builder.WriteString(f.tagStyle.Render(word))
		} else {
			builder.WriteString(stdStyle.Render(word))
		}
	}

	return builder.String()
}

// FormatList implements TodoFormatter for LipglossFormatter
func (f *LipglossFormatter) FormatList(todos []todotxtlib.Todo) []string {
	formatted := make([]string, len(todos))
	for i, todo := range todos {
		// Add line number (index + 1) before the formatted todo
		lineNumber := fmt.Sprintf("%3d ", i+1)
		formatted[i] = f.lineNumberStyle.Render(lineNumber) + f.Format(todo)
	}
	return formatted
}

// PlainFormatter implements TodoFormatter for simple text output
type PlainFormatter struct{}

// NewPlainFormatter creates a new PlainFormatter
func NewPlainFormatter() *PlainFormatter {
	return &PlainFormatter{}
}

// Format implements TodoFormatter for PlainFormatter
func (f *PlainFormatter) Format(todo todotxtlib.Todo) string {
	return todo.Text
}

// FormatList implements TodoFormatter for PlainFormatter
func (f *PlainFormatter) FormatList(todos []todotxtlib.Todo) []string {
	formatted := make([]string, len(todos))
	for i, todo := range todos {
		// Add line number (index + 1) before the formatted todo
		formatted[i] = fmt.Sprintf("%3d %s", i+1, f.Format(todo))
	}
	return formatted
}

// TodoTxtColorFormatter implements TodoFormatter using simple ANSI codes
// to match todo.txt-cli behavior
type TodoTxtColorFormatter struct{}

// NewTodoTxtColorFormatter creates a new TodoTxtColorFormatter
func NewTodoTxtColorFormatter() *TodoTxtColorFormatter {
	return &TodoTxtColorFormatter{}
}

// Format implements TodoFormatter for TodoTxtColorFormatter
func (f *TodoTxtColorFormatter) Format(todo todotxtlib.Todo) string {
	return todo.Text
}

// FormatList implements TodoFormatter for TodoTxtColorFormatter
func (f *TodoTxtColorFormatter) FormatList(todos []todotxtlib.Todo) []string {
	formatted := make([]string, len(todos))
	for i, todo := range todos {
		line := fmt.Sprintf("%d %s", i+1, todo.Text)
		// If task has priority, wrap entire line (including line number) in ANSI color code
		if todo.Priority != "" {
			// ANSI color codes: \033[0;32m for green, \033[0m for reset
			// Priority B uses green (color code 32)
			// For simplicity, use green for all priorities
			// (upstream uses different colors, but let's start with green)
			line = "\033[0;32m" + line + "\033[0m"
		}
		formatted[i] = line
	}
	return formatted
}

// Helper functions
func isProject(word string) bool {
	return strings.HasPrefix(word, "+")
}

func isContext(word string) bool {
	return strings.HasPrefix(word, "@")
}

func isTag(word string) bool {
	return strings.Contains(word, ":")
}
