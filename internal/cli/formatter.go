package cli

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/gkarolyi/togodo/todotxtlib"
)

// LipglossFormatter formats todos using lipgloss styles.
type LipglossFormatter struct {
	projectStyle    lipgloss.Style
	contextStyle    lipgloss.Style
	doneStyle       lipgloss.Style
	priorityStyle   map[string]lipgloss.Style
	tagStyle        lipgloss.Style
	lineNumberStyle lipgloss.Style
}

// NewLipglossFormatter creates a new LipglossFormatter with default styles.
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

func (f *LipglossFormatter) Format(todo todotxtlib.Todo) string {
	var builder strings.Builder
	words := strings.Fields(todo.Text)
	stdStyle := f.priorityStyle[todo.Priority]

	if todo.Done {
		return f.doneStyle.Render(todo.Text)
	}

	for i, word := range words {
		switch {
		case isProject(word):
			builder.WriteString(f.projectStyle.Render(word))
		case isContext(word):
			builder.WriteString(f.contextStyle.Render(word))
		case isTag(word):
			builder.WriteString(f.tagStyle.Render(word))
		default:
			builder.WriteString(stdStyle.Render(word))
		}
		if i < len(words)-1 {
			builder.WriteString(" ")
		}
	}

	return builder.String()
}

func (f *LipglossFormatter) FormatList(todos []todotxtlib.Todo) []string {
	formatted := make([]string, len(todos))
	for i, todo := range todos {
		formatted[i] = f.formatNumbered(todo, i+1)
	}
	return formatted
}

func (f *LipglossFormatter) formatNumbered(todo todotxtlib.Todo, line int) string {
	return f.lineNumberStyle.Render(fmt.Sprintf("%3d ", line)) + f.Format(todo)
}

func PlainFormat(todo todotxtlib.Todo) string {
	return todo.Text
}

func PlainFormatList(todos []todotxtlib.Todo) []string {
	formatted := make([]string, len(todos))
	for i, todo := range todos {
		formatted[i] = fmt.Sprintf("%3d %s", i+1, PlainFormat(todo))
	}
	return formatted
}

func isProject(word string) bool {
	return strings.HasPrefix(word, "+")
}

func isContext(word string) bool {
	return strings.HasPrefix(word, "@")
}

func isTag(word string) bool {
	return strings.Contains(word, ":")
}
