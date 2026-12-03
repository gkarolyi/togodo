package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gkarolyi/togodo/internal/theme"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

var todoStyles = theme.DefaultTodoStyles()

func (m model) View() tea.View {
	// First build the main view
	var mainView string
	if m.filtering {
		mainView += fmt.Sprintf("\nFilter: %s", m.filter)
	}
	mainView += "\n\n"

	// Iterate over our choices
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		selection := " "
		if _, selected := m.selected[i]; selected {
			selection = "*"
		}
		mainView += cursor + selection + " "
		mainView += todoStyles.Render(choice.Todo) + "\n"
	}

	mainView += "\nx: toggle | p: set priority | /: filter | a: add | q: quit\n"
	if m.mutationErr != nil {
		mainView += fmt.Sprintf("\n%v\n", m.mutationErr)
	}
	if m.fileErr != nil {
		mainView += fmt.Sprintf("\nCould not refresh todo file: %v\n", m.fileErr)
	}

	// If we're setting priority, show the priority overlay
	if m.setting {
		width := 40
		height := 3

		popup := stylePrimaryBold.Render("Set Priority") + "\n"
		popup += "A–Z to set priority, 0 to clear" + "\n"
		popup += styleHelp.Render("Esc to cancel")

		overlay := stylePrimary.
			Width(width).
			Height(height).
			Align(lipgloss.Center).
			Border(lipgloss.RoundedBorder()).
			Render(popup)

		return tea.NewView(lipgloss.Place(
			lipgloss.Width(mainView),
			lipgloss.Height(mainView),
			lipgloss.Center,
			lipgloss.Center,
			overlay,
		))
	}

	// If we're adding, overlay the popup on top
	if m.adding {
		mainWidth := lipgloss.Width(mainView)
		width := int(float64(mainWidth) * 0.75)
		height := 3

		popup := stylePrimaryBold.Render("Add New Todo") + "\n"

		popup += todoStyles.Render(todotxtlib.NewTodo(m.input.Value())) + "\n"
		popup += styleHelp.Render("(esc to cancel, enter to save)")

		overlay := stylePrimary.
			Width(width).
			Height(height).
			Align(lipgloss.Center).
			Border(lipgloss.RoundedBorder()).
			Render(popup)

		return tea.NewView(lipgloss.Place(
			lipgloss.Width(mainView),
			lipgloss.Height(mainView),
			lipgloss.Center,
			lipgloss.Center,
			overlay,
		))
	}

	return tea.NewView(mainView)
}
