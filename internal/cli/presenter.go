package cli

import (
	"fmt"
	"io"

	"github.com/charmbracelet/colorprofile"
	"github.com/gkarolyi/togodo/internal/theme"
	"github.com/gkarolyi/togodo/internal/todotxtlib"
)

// Presenter handles formatting and outputting command results.
type Presenter struct {
	styles theme.TodoStyles
	out    io.Writer
}

func NewPresenter(out io.Writer) *Presenter {
	return &Presenter{
		styles: theme.DefaultTodoStyles(),
		out:    colorprofile.NewWriter(out, nil),
	}
}

// Print prints a single todo item.
func (p *Presenter) Print(todo todotxtlib.Todo) error {
	return p.WriteLine(p.styles.Render(todo))
}

// PrintList prints a list of todo items.
func (p *Presenter) PrintList(todos []todotxtlib.Todo) error {
	for i, todo := range todos {
		if err := p.printNumbered(todo, i+1); err != nil {
			return err
		}
	}
	return nil
}

// PrintSearchResults prints matching todos with their original line numbers.
func (p *Presenter) PrintSearchResults(results []todotxtlib.SearchResult) error {
	for _, result := range results {
		if err := p.printNumbered(result.Todo, result.Index+1); err != nil {
			return err
		}
	}
	return nil
}

func (p *Presenter) printNumbered(todo todotxtlib.Todo, line int) error {
	return p.WriteLine(p.styles.LineNumber.Render(fmt.Sprintf("%3d ", line)) + p.styles.Render(todo))
}

// WriteLine writes a single line to the output.
func (p *Presenter) WriteLine(line string) error {
	_, err := fmt.Fprintln(p.out, line)
	return err
}
