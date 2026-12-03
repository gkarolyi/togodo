package cmd

import (
	"fmt"
	"maps"
	"slices"

	"github.com/gkarolyi/togodo/internal/cli"
	"github.com/gkarolyi/togodo/internal/config"
	"github.com/spf13/cobra"
)

func newConfigCmd(presenter *cli.Presenter) *cobra.Command {
	return &cobra.Command{
		Use:   "config [key] [value]",
		Short: "View or set configuration options",
		Long: `View or set options in ~/.config/togodo/config.toml.

Examples:
  togodo config
  togodo config todo_txt_path
  togodo config todo_txt_path ~/my-todos.txt`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			settings, err := config.Load()
			if err != nil {
				return err
			}
			switch len(args) {
			case 0:
				values := settings.All()
				for _, key := range slices.Sorted(maps.Keys(values)) {
					if err := presenter.WriteLine(fmt.Sprintf("%s = %v", key, values[key])); err != nil {
						return err
					}
				}
			case 1:
				value, ok := settings.Get(args[0])
				if !ok {
					return presenter.WriteLine(fmt.Sprintf("Configuration key '%s' is not set", args[0]))
				}
				return presenter.WriteLine(fmt.Sprintf("%s = %v", args[0], value))
			case 2:
				if args[0] != config.TodoPathKey {
					return fmt.Errorf("invalid configuration key %q (valid key: %s)", args[0], config.TodoPathKey)
				}
				if err := settings.SetTodoPath(args[1]); err != nil {
					return err
				}
				return presenter.WriteLine(fmt.Sprintf("Set %s = %s", args[0], args[1]))
			}
			return nil
		},
	}
}
