package cmd

import (
	"strings"

	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
	"github.com/spf13/cobra"
)

// newListCmd creates a new cobra command for listing todos.
func newListCmd(open openTodos, presenter *cli.Presenter) *cobra.Command {
	return &cobra.Command{
		Use:   "list [FILTER]",
		Short: "List and filter items in your todo.txt",
		Long: `Lists tasks in file order. Tasks can optionally be filtered
by passing an optional [FILTER] argument. If no filter is passed, list shows all items in your todo.txt file. Tasks are shown
with a line number to allow you to easily refer to them. For example:

# list all items in your todo.txt file
togodo list

# list all items in your todo.txt file that contain the string '@work'
togodo list '@work'
`,
		Aliases: []string{"ls", "l"},
		Args:    cobra.ArbitraryArgs,
		RunE: withTodos(open, func(service *todotxtlib.Service, args []string) error {
			searchQuery := strings.Join(args, " ")

			// Business logic - delegated to service
			todos := service.SearchTodos(searchQuery)

			// Presentation logic - handled by presenter
			return presenter.PrintSearchResults(todos)
		}),
	}
}
