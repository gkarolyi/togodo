package cli

import (
	"fmt"
	"io"

	"github.com/charmbracelet/colorprofile"
	"github.com/gkarolyi/togodo/todotxtlib"
)

// Presenter handles formatting and outputting command results.
type Presenter struct {
	formatter *LipglossFormatter
	out       io.Writer
}

func NewPresenter(out io.Writer) *Presenter {
	return &Presenter{
		formatter: NewLipglossFormatter(),
		out:       colorprofile.NewWriter(out, nil),
	}
}

// Print prints a single todo item.
func (p *Presenter) Print(todo todotxtlib.Todo) error {
	return p.WriteLine(p.formatter.Format(todo))
}

// PrintList prints a list of todo items.
func (p *Presenter) PrintList(todos []todotxtlib.Todo) error {
	for _, line := range p.formatter.FormatList(todos) {
		if err := p.WriteLine(line); err != nil {
			return err
		}
	}
	return nil
}

// PrintSearchResults prints matching todos with their original line numbers.
func (p *Presenter) PrintSearchResults(results []todotxtlib.SearchResult) error {
	for _, result := range results {
		if err := p.WriteLine(p.formatter.formatNumbered(result.Todo, result.Index+1)); err != nil {
			return err
		}
	}
	return nil
}

// WriteLine writes a single line to the output.
func (p *Presenter) WriteLine(line string) error {
	_, err := fmt.Fprintln(p.out, line)
	return err
}
