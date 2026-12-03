package cmd

import (
	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
	"github.com/spf13/cobra"
)

// newTidyCmd creates a new cobra command for tidying up the todo list.
func newTidyCmd(open openTodos, presenter *cli.Presenter) *cobra.Command {
	return &cobra.Command{
		Use:   "tidy",
		Short: "Tidy up your todo.txt by removing done tasks",
		Long: `Cleans up your todo.txt by removing done tasks, and prints the tasks that were removed.

# tidy up your todo.txt
togodo tidy`,
		Args:    cobra.NoArgs,
		Aliases: []string{"clean"},
		RunE: withTodos(open, func(service *todotxtlib.Service, args []string) error {
			// Business logic - delegated to service
			todos, err := service.RemoveDoneTodos()
			if err != nil {
				return err
			}

			// Presentation logic - handled by presenter
			return presenter.PrintList(todos)
		}),
	}
}
