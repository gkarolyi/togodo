package cli

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/gkarolyi/togodo/cmd"
	"github.com/gkarolyi/togodo/internal/config"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewMoveCmd creates a Cobra command for moving todos
func NewMoveCmd(repo todotxtlib.TodoRepository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "move ITEM# DEST_FILE [SRC_FILE]",
		Short: "Move a todo item to another file",
		Long: `Moves a todo item from current file to another file.

# move task 1 from todo.txt to done.txt
togodo move 1 done.txt

# move task 2 from done.txt to todo.txt
togodo move 2 todo.txt done.txt
`,
		Aliases: []string{"mv"},
		RunE: func(command *cobra.Command, args []string) error {
			// Check arguments
			if len(args) < 2 {
				fmt.Fprintln(command.OutOrStdout(), "usage: togodo move NR DEST [SRC]")
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Parse line number
			lineNum, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Fprintln(command.OutOrStdout(), "usage: togodo move NR DEST [SRC]")
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Determine source and destination files
			var sourceRepo todotxtlib.TodoRepository
			var sourceFile, destFile, sourceFileName, destFileName string

			if len(args) == 3 {
				// Explicit source file provided (args: ITEM# DEST SRC)
				destFile = args[1]
				sourceFile = args[2]

				// Resolve paths
				if !filepath.IsAbs(sourceFile) {
					todoDir := filepath.Dir(config.GetTodoTxtPath())
					sourceFile = filepath.Join(todoDir, sourceFile)
				}
				if !filepath.IsAbs(destFile) {
					todoDir := filepath.Dir(config.GetTodoTxtPath())
					destFile = filepath.Join(todoDir, destFile)
				}

				// Create source repository
				sourceReader := todotxtlib.NewFileReader(sourceFile)
				sourceWriter := todotxtlib.NewFileWriter(sourceFile)
				sourceRepo, err = todotxtlib.NewFileRepository(sourceReader, sourceWriter)
				if err != nil {
					fmt.Fprintf(command.OutOrStdout(), "Failed to open source file: %v\n", err)
					command.SilenceErrors = true
					command.SilenceUsage = true
					return fmt.Errorf("")
				}

				sourceFileName = filepath.Base(sourceFile)
				destFileName = filepath.Base(destFile)
			} else {
				// Implicit source (default todo.txt)
				sourceRepo = repo
				destFile = args[1]

				// Resolve destination path
				if !filepath.IsAbs(destFile) {
					todoDir := filepath.Dir(config.GetTodoTxtPath())
					destFile = filepath.Join(todoDir, destFile)
				}

				sourceFileName = filepath.Base(config.GetTodoTxtPath())
				destFileName = filepath.Base(destFile)
			}

			// Create destination repository
			destReader := todotxtlib.NewFileReader(destFile)
			destWriter := todotxtlib.NewFileWriter(destFile)
			destRepo, err := todotxtlib.NewFileRepository(destReader, destWriter)
			if err != nil {
				fmt.Fprintf(command.OutOrStdout(), "Failed to open destination file: %v\n", err)
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Call business logic
			result, err := cmd.Move(sourceRepo, destRepo, lineNum)
			if err != nil {
				fmt.Fprintln(command.OutOrStdout(), err.Error())
				command.SilenceErrors = true
				command.SilenceUsage = true
				return fmt.Errorf("")
			}

			// Format output
			fmt.Fprintf(command.OutOrStdout(), "%d %s\n", result.LineNumber, result.Todo.Text)
			fmt.Fprintf(command.OutOrStdout(), "TODO: %d moved from '%s' to '%s'.\n",
				result.LineNumber, sourceFileName, destFileName)

			return nil
		},
	}

	// Add force flag (skip confirmation prompt)
	cmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")

	return cmd
}
