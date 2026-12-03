package cmd

import (
	"fmt"

	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
	"github.com/spf13/cobra"
)

// parsePriorityArgs parses CLI arguments for the pri command
// Returns line indices (0-based) and the priority string
func parsePriorityArgs(args []string) ([]int, string, error) {
	if len(args) < 2 {
		return nil, "", fmt.Errorf("pri requires at least a line number and priority")
	}

	priority := args[len(args)-1]
	lineNumberArgs := args[:len(args)-1]

	indices, err := parseLineNumbers(lineNumberArgs)
	if err != nil {
		return nil, "", err
	}

	return indices, priority, nil
}

// newPriCmd creates a new cobra command for setting priority.
func newPriCmd(open openTodos, presenter *cli.Presenter) *cobra.Command {
	return &cobra.Command{
		Use:   "pri [LINE NUMBER]...",
		Short: "Set the priority of a todo item",
		Long: `Set the priority of a todo item.

# set the priority of the todo on line 1 to A
togodo pri 1 A

# set the priority of the todos on lines 1, 2, and 3 to B
togodo pri 1 2 3 B
`,

		Args:    cobra.MinimumNArgs(2),
		Aliases: []string{"p"},
		RunE: withTodos(open, func(service *todotxtlib.Service, args []string) error {
			// Parse priority arguments
			indices, priority, err := parsePriorityArgs(args)
			if err != nil {
				return err
			}

			// Business logic - delegated to service
			todos, err := service.SetPriorities(indices, priority)
			if err != nil {
				return err
			}

			// Presentation logic - handled by presenter
			for _, todo := range todos {
				if err := presenter.Print(todo); err != nil {
					return err
				}
			}
			return nil
		}),
	}
}
