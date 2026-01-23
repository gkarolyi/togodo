package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewDoCmd creates a Cobra command for toggling todo completion
func NewDoCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	doCmd := &cobra.Command{
		Use:   "do ITEM#[,ITEM#,...]",
		Short: "Mark todo item(s) as done (or undone)",
		Long: `Toggles the completion status of one or more todo items.

# mark task 1 as done
togodo do 1

# mark multiple tasks as done
togodo do 1 3 5

# mark multiple tasks using comma separator
togodo do 1,3,5
`,
		Aliases: []string{"x"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check arguments
			if len(args) < 1 {
				fmt.Fprintln(command.OutOrStdout(), "usage: togodo do NR [NR ...]")
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Get flag values from parent (root) command
			noAutoArchive, _ := command.Parent().PersistentFlags().GetBool("no-auto-archive")
			plainMode, _ := command.Parent().PersistentFlags().GetBool("plain")

			// TODO: Use plainMode flag
			_ = plainMode

			// Parse line numbers - handle both space-separated and comma-separated
			var lineNumbers []int
			for _, arg := range args {
				// Check if this arg contains commas
				if strings.Contains(arg, ",") {
					// Split by comma and parse each
					parts := strings.Split(arg, ",")
					for _, part := range parts {
						lineNum, err := strconv.Atoi(strings.TrimSpace(part))
						if err != nil {
							fmt.Fprintln(command.OutOrStdout(), "usage: togodo do NR [NR ...]")
							command.SilenceErrors = true
							command.SilenceUsage = true
							return fmt.Errorf("")
						}
						lineNumbers = append(lineNumbers, lineNum)
					}
				} else {
					// Single line number
					lineNum, err := strconv.Atoi(arg)
					if err != nil {
						fmt.Fprintln(command.OutOrStdout(), "usage: togodo do NR [NR ...]")
						command.SilenceErrors = true
						command.SilenceUsage = true
						return fmt.Errorf("")
					}
					lineNumbers = append(lineNumbers, lineNum)
				}
			}

			// Convert line numbers to array indices
			indices := make([]int, 0, len(lineNumbers))
			for _, lineNum := range lineNumbers {
				index := repo.FindIndexByLineNumber(lineNum)
				if index == -1 {
					fmt.Fprintf(command.OutOrStdout(), "TODO: No task %d.\n", lineNum)
					command.SilenceErrors = true
					command.SilenceUsage = true
					return fmt.Errorf("")
				}
				indices = append(indices, index)
			}

			// Call business logic
			result, err := cmd.Do(repo, indices, !noAutoArchive)
			if err != nil {
				// Check for "already done" error
				if strings.Contains(err.Error(), "already marked done") {
					fmt.Fprintln(command.OutOrStdout(), err.Error())
					command.SilenceErrors = true
					command.SilenceUsage = true
					return fmt.Errorf("")
				}
				return err
			}

			// Format output to match todo.txt-cli
			for _, todo := range result.MarkedTodos {
				fmt.Fprintf(command.OutOrStdout(), "%d %s\n", todo.LineNumber, todo.Text)
				fmt.Fprintf(command.OutOrStdout(), "TODO: %d marked as done.\n", todo.LineNumber)
			}

			// Show archived tasks if any
			if len(result.ArchivedTodos) > 0 {
				for _, todo := range result.ArchivedTodos {
					fmt.Fprintln(command.OutOrStdout(), todo.Text)
				}
				fmt.Fprintln(command.OutOrStdout(), "TODO: $HOME/todo.txt archived.")
			}
			return nil
		},
	}

	return doCmd
}
