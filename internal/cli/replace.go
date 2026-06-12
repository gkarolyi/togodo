package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewReplaceCmd creates a Cobra command for replacing todos
func NewReplaceCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "replace ITEM# \"UPDATED ITEM\"",
		Short: "Replace a todo item with new text",
		Long: `Replaces the entire text of a todo item.

# replace task 1 with new text
togodo replace 1 "new task text"
`,
		Args: cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, args []string) error {
			// Parse line number (1-based)
			lineNum, err := strconv.Atoi(args[0])
			if err != nil {
				// Show simple usage message and suppress Cobra's usage
				fmt.Fprintln(command.OutOrStdout(), "usage: togodo replace NR \"UPDATED ITEM\"")
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Find the array index for this line number
			index := repo.FindIndexByLineNumber(lineNum)
			if index == -1 {
				// Show simple error message and suppress Cobra's usage
				fmt.Fprintf(command.OutOrStdout(), "TODO: No task %d.\n", lineNum)
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Get new text (join remaining args) and squash newlines
			newText := strings.Join(args[1:], " ")
			// Handle both actual newlines and escaped \n sequences
			newText = strings.ReplaceAll(newText, "\\n", " ")
			newText = strings.ReplaceAll(newText, "\n", " ")

			// Call business logic
			result, err := cmd.Replace(repo, index, newText)
			if err != nil {
				return err
			}

			// Format output to match todo.txt-cli
			fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.OldTodo.Text)
			fmt.Fprintf(command.OutOrStdout(), "TODO: Replaced task with:\n")
			fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.NewTodo.Text)
			return nil
		},
	}
}
