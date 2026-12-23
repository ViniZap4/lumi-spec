package notefile

import (
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// Fold is the form texts are compared in (NF15): decomposed, without the
// marks U+0300 to U+036F, in lower case.
func Fold(s string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f {
			return -1
		}
		return r
	}, ops.NFDKey(s)))
}

// Finds reports whether the query finds the note file at path (NF15).
func Finds(path, file, query string) bool {
	m := Read(path, file)
	fields := append([]string{m.Title, path, Split(file).Body}, m.Tags...)
	for i := range fields {
		fields[i] = Fold(fields[i])
	}
	for i, part := range strings.Split(Fold(query), `"`) {
		words := strings.Fields(part)
		if i%2 == 1 && len(words) > 0 { // between quotes: side by side
			words = []string{strings.Join(words, " ")}
		}
		for _, w := range words {
			found := false
			for _, f := range fields {
				found = found || strings.Contains(f, w)
			}
			if !found {
				return false
			}
		}
	}
	return true
}
