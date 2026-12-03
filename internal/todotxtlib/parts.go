package todotxtlib

import "strings"

type PartKind uint8

const (
	TextPart PartKind = iota
	ProjectPart
	ContextPart
	TagPart
)

type Part struct {
	Text string
	Kind PartKind
}

// Parts returns the todo's display words with their todo.txt roles.
func (t Todo) Parts() []Part {
	var parts []Part
	for word := range strings.FieldsSeq(t.Text) {
		part := Part{Text: word}
		switch {
		case strings.HasPrefix(word, "+") && projectRe.MatchString(word):
			part.Kind = ProjectPart
		case strings.HasPrefix(word, "@") && contextRe.MatchString(word):
			part.Kind = ContextPart
		case strings.Contains(word, ":"):
			part.Kind = TagPart
		}
		parts = append(parts, part)
	}
	return parts
}
