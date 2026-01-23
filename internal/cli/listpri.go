package cli

import (
	"fmt"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewListpriCmd creates a Cobra command for listing todos by priority
func NewListpriCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "listpri [PRIORITY] [TERM...]",
		Short: "List todos with specific priority",
		Long: `Lists all todos with the specified priority.

# list all A-priority tasks
togodo listpri A

# list tasks with priority A-C
togodo listpri A-C

# list tasks with priority B or X
togodo listpri BX

# list priority B tasks containing "urgent"
togodo listpri B urgent
`,
		Aliases: []string{"lsp"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check for plain mode
			plainMode, _ := command.Flags().GetBool("plain")
			if !plainMode {
				// Check parent (root) flag
				if parent := command.Parent(); parent != nil {
					plainMode, _ = parent.PersistentFlags().GetBool("plain")
				}
			}

			// Call business logic with all arguments
			result, err := cmd.Listpri(repo, args)
			if err != nil {
				return err
			}

			// Format output to match todo.txt-cli
			for i, todo := range result.Todos {
				line := fmt.Sprintf("%d %s", result.LineNumbers[i], todo.Text)
				// Add ANSI color for prioritized tasks if not in plain mode
				if !plainMode && todo.Priority != "" {
					colorCode := getPriorityColor(todo.Priority)
					line = colorCode + line + "\033[0m"
				}
				fmt.Fprintln(command.OutOrStdout(), line)
			}
			fmt.Fprintln(command.OutOrStdout(), "--")
			fmt.Fprintf(command.OutOrStdout(), "TODO: %d of %d tasks shown\n", len(result.Todos), result.TotalCount)
			return nil
		},
	}
}

// getPriorityColor returns the ANSI color code for a given priority
func getPriorityColor(priority string) string {
	// Color mapping based on upstream todo.txt-cli behavior
	switch priority {
	case "A":
		return "\033[0;33m" // Yellow
	case "B":
		return "\033[0;32m" // Green
	case "C":
		return "\033[1;34m" // Bold blue
	default:
		return "\033[0;32m" // Default to green
	}
}
