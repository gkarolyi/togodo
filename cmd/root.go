/*
Copyright © 2024 Gergely Karolyi

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"fmt"

	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/internal/config"
	"github.com/gkarolyi/togodo/internal/tui"
	"github.com/gkarolyi/togodo/todotxtlib"
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root command and its subcommands.
func NewRootCmd(presenter *cli.Presenter) *cobra.Command {
	var service todotxtlib.Service
	configCmd := NewConfigCmd(presenter)
	rootCmd := &cobra.Command{
		Use:   "togodo",
		Short: "A CLI tool for managing your todo.txt",
		Long:  `togodo is a CLI tool for managing your todo.txt file.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(&service)
		},
	}

	var file string
	rootCmd.PersistentFlags().StringVarP(&file, "file", "f", "", "Specify the todo.txt file to use")
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if err := config.InitConfig(); err != nil {
			return fmt.Errorf("initialize config: %w", err)
		}
		if cmd == configCmd {
			return nil
		}
		path := config.GetTodoTxtPath()
		if file != "" {
			path = config.ExpandHome(file)
		}
		store, err := todotxtlib.NewFileStore(path)
		if err != nil {
			return fmt.Errorf("open todo file %q: %w", path, err)
		}
		service = *todotxtlib.NewService(store)
		return nil
	}

	rootCmd.AddCommand(
		NewAddCmd(&service, presenter),
		NewDoCmd(&service, presenter),
		NewListCmd(&service, presenter),
		NewPriCmd(&service, presenter),
		NewTidyCmd(&service, presenter),
		configCmd,
	)

	return rootCmd
}
