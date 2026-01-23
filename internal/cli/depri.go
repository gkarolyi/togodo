package cli

import (
	"fmt"
	"strconv"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewDepriCmd creates a Cobra command for removing priority
func NewDepriCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "depri ITEM# [ITEM#...]",
		Short: "Remove priority from todo items",
		Long: `Removes the priority from one or more todo items.

# remove priority from task 1
togodo depri 1

# remove priority from multiple tasks
togodo depri 1 2 3
`,
		Aliases: []string{"dp"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check arguments
			if len(args) < 1 {
				fmt.Fprintln(command.OutOrStdout(), "usage: togodo depri NR [NR ...]")
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			var hadError bool
			// Process each line number
			for _, arg := range args {
				// Parse line number (1-based)
				lineNum, err := strconv.Atoi(arg)
				if err != nil {
					fmt.Fprintln(command.OutOrStdout(), "usage: togodo depri NR [NR ...]")
					command.SilenceErrors = true
					command.SilenceUsage = true
					return fmt.Errorf("")
				}

				// Find the array index for this line number
				index := repo.FindIndexByLineNumber(lineNum)
				if index == -1 {
					hadError = true
					fmt.Fprintf(command.OutOrStdout(), "TODO: No task %d.\n", lineNum)
					continue
				}

				// Call business logic
				result, err := cmd.Depri(repo, index)
				if err != nil {
					hadError = true
					fmt.Fprintln(command.OutOrStdout(), err.Error())
					continue
				}

				// Format output
				fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.Todo.Text)
				fmt.Fprintf(command.OutOrStdout(), "TODO: %d deprioritized.\n", result.LineNumber)
			}

			// Return error without message if any command failed
			if hadError {
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}
			return nil
		},
	}
}
