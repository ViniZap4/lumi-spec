package vectors

import (
	"fmt"
	"unicode/utf16"
)

// Edit is one ranged Y.Text operation in UTF-16 code units, the unit of
// yrs and JavaScript. Vectors list edits in application order.
type Edit struct {
	Op     string `json:"op"` // "delete" | "insert"
	Index  int    `json:"index"`
	Length int    `json:"length,omitempty"`
	Text   string `json:"text,omitempty"`
}

func isHigh(c uint16) bool { return c >= 0xd800 && c <= 0xdbff }
func isLow(c uint16) bool  { return c >= 0xdc00 && c <= 0xdfff }

// UTF16Len is the length of s in UTF-16 code units.
func UTF16Len(s string) int { return len(utf16.Encode([]rune(s))) }

// PrefixSuffix is the reference for docs/CRDT-CLIENT-PROTOCOL.md §3.2: one
// hunk from the common prefix and suffix, backed off so a surrogate pair is
// never split. It returns nil when the texts are equal.
func PrefixSuffix(cur, next string) []Edit {
	if cur == next {
		return nil
	}
	a, b := utf16.Encode([]rune(cur)), utf16.Encode([]rune(next))
	p, max := 0, min(len(a), len(b))
	for p < max && a[p] == b[p] {
		p++
	}
	s, smax := 0, min(len(a), len(b))-p
	for s < smax && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	if p > 0 && isHigh(a[p-1]) {
		p--
	}
	if s > 0 && isLow(a[len(a)-s]) {
		s--
	}
	var out []Edit
	if del := len(a) - p - s; del > 0 {
		out = append(out, Edit{Op: "delete", Index: p, Length: del})
	}
	if ins := b[p : len(b)-s]; len(ins) > 0 {
		out = append(out, Edit{Op: "insert", Index: p, Text: string(utf16.Decode(ins))})
	}
	return out
}

// ApplyEdits applies edits in order to s (UTF-16 indices). It refuses an
// out-of-range edit and any edit that would leave a lone surrogate.
func ApplyEdits(s string, edits []Edit) (string, error) {
	u := utf16.Encode([]rune(s))
	for i, e := range edits {
		switch e.Op {
		case "delete":
			if e.Index < 0 || e.Length <= 0 || e.Index+e.Length > len(u) {
				return "", fmt.Errorf("edit %d: delete(%d,%d) out of range (len %d)", i, e.Index, e.Length, len(u))
			}
			u = append(u[:e.Index:e.Index], u[e.Index+e.Length:]...)
		case "insert":
			if e.Index < 0 || e.Index > len(u) || e.Text == "" {
				return "", fmt.Errorf("edit %d: insert at %d out of range (len %d) or empty", i, e.Index, len(u))
			}
			ins := utf16.Encode([]rune(e.Text))
			u = append(u[:e.Index:e.Index], append(ins, u[e.Index:]...)...)
		default:
			return "", fmt.Errorf("edit %d: unknown op %q", i, e.Op)
		}
		if splitsPair(u) {
			return "", fmt.Errorf("edit %d leaves a lone surrogate", i)
		}
	}
	return string(utf16.Decode(u)), nil
}

func splitsPair(u []uint16) bool {
	for i := 0; i < len(u); i++ {
		switch {
		case isHigh(u[i]):
			if i+1 >= len(u) || !isLow(u[i+1]) {
				return true
			}
			i++
		case isLow(u[i]):
			return true
		}
	}
	return false
}

// EditCost sums deleted and inserted UTF-16 units and counts distinct hunk
// positions.
func EditCost(edits []Edit) (deleted, inserted, hunks int) {
	at := map[int]bool{}
	for _, e := range edits {
		at[e.Index] = true
		if e.Op == "delete" {
			deleted += e.Length
		} else {
			inserted += UTF16Len(e.Text)
		}
	}
	return deleted, inserted, len(at)
}

// SliceUTF16 returns s[from:to] in UTF-16 units.
func SliceUTF16(s string, from, to int) string {
	u := utf16.Encode([]rune(s))
	return string(utf16.Decode(u[from:to]))
}
