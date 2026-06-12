package cli

import (
	"fmt"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewAddMCmd creates a Cobra command for adding multiple todos from multiline text
func NewAddMCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "addm [MULTILINE_TASK]",
		Short: "Add multiple todo items from multiline text",
		Long: `Adds multiple tasks to the list, one per line.

# add multiple tasks
togodo addm "Buy milk\nCall mom\nPay bills"
`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			// Check if auto-dating is enabled via -t flag or config
			dateFlag, _ := command.Root().Flags().GetBool("date-on-add")
			autoDate := dateFlag || viper.GetBool("auto_add_creation_date")

			// Join args and convert escaped newlines to actual newlines
			text := strings.Join(args, " ")
			text = strings.ReplaceAll(text, "\\n", "\n")

			// Use AddMultiple to create separate tasks
			result, err := cmd.AddMultiple(repo, text, autoDate)
			if err != nil {
				return err
			}

			// Format output - show each added task
			for i, todo := range result.Todos {
				fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumbers[i], todo.Text)
				fmt.Fprintf(command.OutOrStdout(), "TODO: %d added.\n", result.LineNumbers[i])
			}

			return nil
		},
	}
}
