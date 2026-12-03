package todotxtlib

import (
	"slices"
	"testing"
)

func TestTodoParts(t *testing.T) {
	todo := NewTodo("(B) Pay bill +home @desk due:2027-01-01")
	want := []Part{
		{Text: "(B)", Kind: TextPart},
		{Text: "Pay", Kind: TextPart},
		{Text: "bill", Kind: TextPart},
		{Text: "+home", Kind: ProjectPart},
		{Text: "@desk", Kind: ContextPart},
		{Text: "due:2027-01-01", Kind: TagPart},
	}
	if got := todo.Parts(); !slices.Equal(got, want) {
		t.Fatalf("Parts() = %v, want %v", got, want)
	}
}
