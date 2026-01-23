package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewDelCmd creates a Cobra command for deleting todos
func NewDelCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "del ITEM#...",
		Short: "Delete todo item(s)",
		Long: `Deletes one or more todo items from the list.

# delete task 1
togodo del 1

# delete multiple tasks
togodo del 1 3 5
`,
		Aliases: []string{"rm"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check arguments
			if len(args) < 1 {
				fmt.Fprintln(command.OutOrStdout(), "usage: togodo del NR [TERM]")
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Determine if this is a term delete or task delete
			// If we have 2+ args and the second arg is not a number, treat as term delete
			if len(args) >= 2 {
				_, err := strconv.Atoi(args[1])
				if err != nil {
					// Second arg is not a number - this is a term delete
					return handleDelTerm(command, repo, args)
				}
			}

			// Handle as task delete (single or multiple)
			return handleDelTasks(command, repo, args)
		},
	}

	// Add force flag (skip confirmation prompt)
	cmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")

	return cmd
}

func handleDelTasks(command *cobra.Command, repo todotxtlib.TodoRepository, args []string) error {
	// Parse all line numbers (1-based)
	indices := make([]int, 0, len(args))
	for _, arg := range args {
		lineNum, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintln(command.OutOrStdout(), "usage: togodo del NR [TERM]")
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
		indices = append(indices, index)
	}

	// Call business logic
	result, err := cmd.Del(repo, indices)
	if err != nil {
		fmt.Fprintln(command.OutOrStdout(), err.Error())
		command.SilenceErrors = true
		command.SilenceUsage = true
		return fmt.Errorf("")
	}

	// Format output - show each deleted task
	for _, deleted := range result.DeletedTodos {
		fmt.Fprintf(command.OutOrStdout(), "%d %s\n", deleted.LineNumber, deleted.Text)
	}
	if len(result.DeletedTodos) == 1 {
		fmt.Fprintf(command.OutOrStdout(), "TODO: %d deleted.\n", result.DeletedTodos[0].LineNumber)
	} else {
		fmt.Fprintf(command.OutOrStdout(), "TODO: %d tasks deleted.\n", len(result.DeletedTodos))
	}
	return nil
}

func handleDelTerm(command *cobra.Command, repo todotxtlib.TodoRepository, args []string) error {
	// Parse line number (first arg)
	lineNum, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintln(command.OutOrStdout(), "usage: togodo del NR [TERM]")
		command.SilenceErrors = true
		command.SilenceUsage = true
		return fmt.Errorf("")
	}

	// Find the array index
	index := repo.FindIndexByLineNumber(lineNum)
	if index == -1 {
		fmt.Fprintf(command.OutOrStdout(), "TODO: No task %d.\n", lineNum)
		command.SilenceErrors = true
		command.SilenceUsage = true
		return fmt.Errorf("")
	}

	// Get the todo first to show it
	todo, err := repo.Get(index)
	if err != nil {
		fmt.Fprintln(command.OutOrStdout(), err.Error())
		command.SilenceErrors = true
		command.SilenceUsage = true
		return fmt.Errorf("")
	}

	// Join remaining args as the term to delete
	term := strings.Join(args[1:], " ")

	// Call business logic
	result, err := cmd.DelTerm(repo, index, term)
	if err != nil {
		// Show original todo and custom error message
		fmt.Fprintf(command.OutOrStdout(), "%d %s\n", todo.LineNumber, todo.Text)
		fmt.Fprintf(command.OutOrStdout(), "TODO: '%s' not found; no removal done.\n", term)
		command.SilenceErrors = true
		command.SilenceUsage = true
		return fmt.Errorf("")
	}

	// Format output - show modified todo
	fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.OriginalText)
	fmt.Fprintf(command.OutOrStdout(), "TODO: Removed '%s' from task.\n", result.RemovedTerm)
	fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.ModifiedText)
	return nil
}
