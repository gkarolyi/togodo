package cli

import (
	"fmt"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewListCmd creates a Cobra command for listing todos
func NewListCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "list [FILTER]",
		Short: "List all todo items",
		Long: `Lists all todo items, optionally filtered by search term.

# list all tasks
togodo list

# list tasks containing "milk"
togodo list milk

# list without colors
togodo -p list
togodo list --plain
`,
		Aliases: []string{"l", "ls"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check for plain mode (either local or global flag)
			plainMode, _ := command.Flags().GetBool("plain")
			if !plainMode {
				// Check parent (root) flag
				if parent := command.Parent(); parent != nil {
					plainMode, _ = parent.PersistentFlags().GetBool("plain")
				}
			}

			// Get search filter if provided
			searchQuery := ""
			if len(args) > 0 {
				searchQuery = args[0]
			}

			// Call business logic
			result, err := cmd.List(repo, searchQuery)
			if err != nil {
				return err
			}

			// Choose formatter based on plain flag
			var formatter TodoFormatter
			if plainMode {
				formatter = NewPlainFormatter()
			} else {
				formatter = NewTodoTxtColorFormatter()
			}

			// Format output with optional highlighting
			// Note: FormatList includes line numbers, but we need to use result.LineNumbers
			// which may not be sequential (e.g., when filtering)
			for i, todo := range result.Todos {
				formatted := formatter.Format(todo)
				line := fmt.Sprintf("%d %s", result.LineNumbers[i], formatted)
				// For prioritized tasks with color formatter, wrap entire line
				if todo.Priority != "" && !plainMode {
					line = "\033[0;32m" + line + "\033[0m"
				}
				fmt.Fprintln(command.OutOrStdout(), line)
			}
			fmt.Fprintln(command.OutOrStdout(), "--")
			fmt.Fprintf(command.OutOrStdout(), "TODO: %d of %d tasks shown\n", result.ShownCount, result.TotalCount)
			return nil
		},
	}
}
