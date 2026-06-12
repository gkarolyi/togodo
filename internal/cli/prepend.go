package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewPrependCmd creates a Cobra command for prepending to todos
func NewPrependCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "prepend NR \"TEXT TO PREPEND\"",
		Short: "Prepend text to a todo item",
		Long: `Prepends text to the beginning of a todo item, preserving priority and date.

# prepend text to task 2
togodo prepend 2 "really"
`,
		Aliases: []string{"prep"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check arguments
			if len(args) < 2 {
				fmt.Fprintln(command.OutOrStdout(), `usage: togodo prepend NR "TEXT TO PREPEND"`)
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Parse line number (1-based)
			lineNum, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Fprintln(command.OutOrStdout(), `usage: togodo prepend NR "TEXT TO PREPEND"`)
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Find the array index for this line number
			index := repo.FindIndexByLineNumber(lineNum)
			if index == -1 {
				fmt.Fprintf(command.OutOrStdout(), "TODO: No task %d.\n", lineNum)
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Get text to prepend and squash newlines
			text := strings.Join(args[1:], " ")
			// Handle both actual newlines and escaped \n sequences
			text = strings.ReplaceAll(text, "\\n", " ")
			text = strings.ReplaceAll(text, "\n", " ")

			// Call business logic
			result, err := cmd.Prepend(repo, index, text)
			if err != nil {
				return err
			}

			// Format output
			fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.Todo.Text)
			return nil
		},
	}
}
