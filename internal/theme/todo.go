package theme

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

type TodoStyles struct {
	Project, Context, Done, Tag, LineNumber lipgloss.Style
	Priority                                map[string]lipgloss.Style
}

func DefaultTodoStyles() TodoStyles {
	return TodoStyles{
		Project:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4")),
		Context:    lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("#04B575")),
		Done:       lipgloss.NewStyle().Strikethrough(true).Foreground(lipgloss.Color("#7F98AF")),
		Tag:        lipgloss.NewStyle().Underline(true).Foreground(lipgloss.Color("#96C5B0")),
		LineNumber: lipgloss.NewStyle().Foreground(lipgloss.Color("#7F98AF")),
		Priority: map[string]lipgloss.Style{
			"A": lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#D40B23")),
			"B": lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF6700")),
			"C": lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#0FFF95")),
		},
	}
}

func (s TodoStyles) Render(todo todotxtlib.Todo) string {
	if todo.Done {
		return s.Done.Render(todo.Text)
	}

	var result strings.Builder
	for i, part := range todo.Parts() {
		if i > 0 {
			result.WriteByte(' ')
		}
		style := s.Priority[todo.Priority]
		switch part.Kind {
		case todotxtlib.ProjectPart:
			style = s.Project
		case todotxtlib.ContextPart:
			style = s.Context
		case todotxtlib.TagPart:
			style = s.Tag
		}
		result.WriteString(style.Render(part.Text))
	}
	return result.String()
}
