package cli

import (
	"fmt"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewListpriCmd creates a Cobra command for listing todos by priority
func NewListpriCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "listpri [PRIORITY]",
		Short: "List todos with specific priority",
		Long: `Lists all todos with the specified priority.

# list all A-priority tasks
togodo listpri A
`,
		Args:    cobra.MaximumNArgs(1),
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

			// Default to listing all priorities
			priority := ""
			if len(args) > 0 {
				priority = strings.ToUpper(args[0])
			}

			// Call business logic
			result, err := cmd.Listpri(repo, priority)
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
