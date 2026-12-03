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
	"github.com/gkarolyi/togodo/internal/todotxtlib"
	"github.com/gkarolyi/togodo/internal/tui"
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root command and its subcommands.
func NewRootCmd(presenter *cli.Presenter) *cobra.Command {
	var file string
	open := func() (*todotxtlib.Service, error) {
		settings, err := config.Load()
		if err != nil {
			return nil, err
		}
		path := settings.TodoPath()
		if file != "" {
			path = config.ExpandHome(file)
		}
		service, err := todotxtlib.OpenService(path)
		if err != nil {
			return nil, fmt.Errorf("open todo file %q: %w", path, err)
		}
		return service, nil
	}

	rootCmd := &cobra.Command{
		Use:   "togodo",
		Short: "A CLI tool for managing your todo.txt",
		Long:  `togodo is a CLI tool for managing your todo.txt file.`,
		RunE: withTodos(open, func(service *todotxtlib.Service, _ []string) error {
			return tui.Run(service)
		}),
	}

	rootCmd.PersistentFlags().StringVarP(&file, "file", "f", "", "Specify the todo.txt file to use")
	rootCmd.AddCommand(
		newAddCmd(open, presenter),
		newDoCmd(open, presenter),
		newListCmd(open, presenter),
		newPriCmd(open, presenter),
		newTidyCmd(open, presenter),
		newConfigCmd(presenter),
	)

	return rootCmd
}

type openTodos func() (*todotxtlib.Service, error)

func withTodos(open openTodos, run func(*todotxtlib.Service, []string) error) func(*cobra.Command, []string) error {
	return func(_ *cobra.Command, args []string) error {
		service, err := open()
		if err != nil {
			return err
		}
		return run(service, args)
	}
}
