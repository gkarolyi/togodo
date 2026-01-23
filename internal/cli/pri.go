package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewPriCmd creates a Cobra command for setting priority
func NewPriCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "pri [LINE_NUMBER] [PRIORITY]",
		Short: "Set priority of a todo item",
		Long: `Sets the priority of a todo item (A, B, C, etc.).

# set task 1 to priority A
togodo pri 1 A

# set multiple tasks
togodo pri 1 A 2 B 3 C
`,
		Args: func(cmd *cobra.Command, args []string) error {
			// Must have even number of args and at least 2
			if len(args) < 2 || len(args)%2 != 0 {
				return fmt.Errorf("must provide line number and priority pairs")
			}
			return nil
		},
		Aliases: []string{"p"},
		RunE: func(command *cobra.Command, args []string) error {
			// Process pairs of (line number, priority)
			for i := 0; i < len(args); i += 2 {
				lineNumStr := args[i]
				priorityStr := args[i+1]

				// Parse line number (1-based)
				lineNum, err := strconv.Atoi(lineNumStr)
				if err != nil {
					// Show simple usage message and suppress Cobra's usage
					fmt.Fprintln(command.OutOrStdout(), "usage: togodo pri NR PRIORITY [NR PRIORITY ...]")
					fmt.Fprintln(command.OutOrStdout(), "note: PRIORITY must be anywhere from A to Z.")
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

				// Get priority (normalize to uppercase)
				priority := strings.ToUpper(priorityStr)

				// Call business logic
				result, err := cmd.SetPriority(repo, []int{index}, priority)
				if err != nil {
					// Check if this is an "already prioritized" error
					if strings.Contains(err.Error(), "already prioritized") {
						// Get the todo to show its text
						todo, getErr := repo.Get(index)
						if getErr == nil {
							fmt.Fprintf(command.OutOrStdout(), "%d %s\n", lineNum, todo.Text)
						}
						// Show simple error message and suppress Cobra's usage
						fmt.Fprintln(command.OutOrStdout(), err.Error())
						command.SilenceErrors = true
						command.SilenceUsage = true
						return fmt.Errorf("")
					}
					return err
				}

				// Format output to match todo.txt-cli
				for j, todo := range result.UpdatedTodos {
					fmt.Fprintf(command.OutOrStdout(), "%d %s\n", lineNum, todo.Text)

					// Show appropriate message based on whether it was a re-prioritization
					oldPriority := result.OldPriorities[j]
					if oldPriority != "" {
						// Re-prioritization: task already had a priority
						fmt.Fprintf(command.OutOrStdout(), "TODO: %d re-prioritized from (%s) to (%s).\n", lineNum, oldPriority, priority)
					} else {
						// First-time prioritization
						fmt.Fprintf(command.OutOrStdout(), "TODO: %d prioritized (%s).\n", lineNum, priority)
					}
				}
			}
			return nil
		},
	}
}
