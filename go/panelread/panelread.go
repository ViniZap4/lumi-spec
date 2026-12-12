// Package panelread is the reference for the panel body's "Reading first"
// rules (docs/SPEC-QUADRO-VIVO.md §11): which first H1 repeats the title
// and is not rendered (Title), and where a keyboard entry puts the caret
// (Landing). Vectors: vectors/panelread.
//
// Text is split into lines on "\n"; a trailing "\r" is ignored. Line
// numbers are 0-based. Offsets are UTF-16 code units (the web's and
// Apple's string offsets).
package panelread

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
)

// Range is a half-open line range [Start, End).
type Range struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

var (
	atxH1     = regexp.MustCompile(`^ {0,3}#(?:[ \t]+(.*?))?[ \t]*$`)
	closing   = regexp.MustCompile(`(?:^|[ \t]+)#+[ \t]*$`)
	setextH1  = regexp.MustCompile(`^ {0,3}=+[ \t]*$`)
	setextAny = regexp.MustCompile(`^ {0,3}(?:=+|-+)[ \t]*$`)
	wikilink  = regexp.MustCompile(`!?\[\[([^\]|]*)(?:\|([^\]]*))?\]\]`)
	mdlink    = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	markup    = regexp.MustCompile("\\*|`|~~|==")
	space     = regexp.MustCompile(`\s+`)
	// A line that opens a block other than a paragraph.
	blockStart = regexp.MustCompile(`^ {0,3}(?:#{1,6}(?:[ \t]|$)|[-*+][ \t]|\d{1,9}[.)][ \t]|>|` + "```" + `|~~~|\||<|\$\$|!\[\[|(?:-[ \t]*){3,}$|(?:\*[ \t]*){3,}$|(?:_[ \t]*){3,}$)`)
	fence      = regexp.MustCompile("^ {0,3}(```+|~~~+)")
)

func lines(body string) []string {
	ls := strings.Split(body, "\n")
	for i, l := range ls {
		ls[i] = strings.TrimSuffix(l, "\r")
	}
	return ls
}

func blank(l string) bool { return strings.TrimSpace(l) == "" }

// Fold is the title comparison form: inner whitespace runs collapsed to
// one space, trimmed, Unicode lower case (not locale-aware).
func Fold(s string) string {
	return strings.ToLower(strings.TrimSpace(space.ReplaceAllString(s, " ")))
}

// HeadingText is a heading's plain text: a closing `#` run (only when it
// follows a space or tab, or is the whole content, as CommonMark) removed,
// links and wikilinks reduced to their visible text, and the characters
// `*` and backtick and the pairs `~~` and `==` dropped (`_` stays).
func HeadingText(raw string) string {
	s := closing.ReplaceAllString(raw, "")
	s = wikilink.ReplaceAllStringFunc(s, func(m string) string {
		g := wikilink.FindStringSubmatch(m)
		if g[2] != "" {
			return g[2]
		}
		return g[1]
	})
	s = mdlink.ReplaceAllString(s, "$1")
	return markup.ReplaceAllString(s, "")
}

// SameTitle reports whether a heading's text equals the title.
func SameTitle(heading, title string) bool {
	t := Fold(title)
	return t != "" && Fold(HeadingText(heading)) == t
}

// Title is the first block when it is an H1 equal to the title: an ATX
// `# …` line, or a one-line setext heading with its `===` underline.
func Title(body, title string) *Range {
	if Fold(title) == "" {
		return nil
	}
	ls := lines(body)
	i := 0
	for i < len(ls) && blank(ls[i]) {
		i++
	}
	if i == len(ls) {
		return nil
	}
	if m := atxH1.FindStringSubmatch(ls[i]); m != nil {
		if SameTitle(m[1], title) {
			return &Range{i, i + 1}
		}
		return nil
	}
	if i+1 < len(ls) && setextH1.MatchString(ls[i+1]) && !blockStart.MatchString(ls[i]) && SameTitle(ls[i], title) {
		return &Range{i, i + 2}
	}
	return nil
}

func u16(s string) int { return len(utf16.Encode([]rune(s))) }

// lastChar is the UTF-16 offset of the last code point of line k with
// trailing spaces and tabs removed (its start when the line is empty).
func lastChar(ls []string, starts []int, k int) int {
	t := strings.TrimRightFunc(ls[k], func(r rune) bool { return r == ' ' || r == '\t' })
	rs := []rune(t)
	if len(rs) == 0 {
		return starts[k]
	}
	return starts[k] + u16(string(rs[:len(rs)-1]))
}

// Landing is the caret of a keyboard entry with no remembered caret: the
// last character of the first paragraph after a hidden title. Headings
// (ATX and setext), lists, quotes, tables, thematic breaks, fenced code,
// `$$` math, HTML blocks (a line starting with `<`, to the next blank
// line) and `![[embed]]` lines are not paragraphs and are skipped. With
// no paragraph: the last character of the first non-blank line after
// the title; with nothing after the title, the body's last non-space
// character; an empty body, 0.
func Landing(body, title string) int {
	ls := lines(body)
	raw := strings.Split(body, "\n")
	starts := make([]int, len(ls))
	off := 0
	for i := range raw {
		starts[i] = off
		off += u16(raw[i]) + 1
	}
	from := 0
	h := Title(body, title)
	if h != nil {
		from = h.End
	}
	first := -1
	for k := from; k < len(ls); k++ {
		l := ls[k]
		if blank(l) {
			continue
		}
		if first < 0 {
			first = k
		}
		if m := fence.FindStringSubmatch(l); m != nil {
			mark := m[1][:3]
			for k++; k < len(ls) && !strings.HasPrefix(strings.TrimLeft(ls[k], " "), mark); k++ {
			}
			continue
		}
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "$$") {
			if !(len(t) > 4 && strings.HasSuffix(t, "$$")) {
				for k++; k < len(ls) && !strings.Contains(ls[k], "$$"); k++ {
				}
			}
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(l, " "), "<") {
			for k+1 < len(ls) && !blank(ls[k+1]) {
				k++
			}
			continue
		}
		if blockStart.MatchString(l) {
			continue
		}
		e := k
		for e+1 < len(ls) && !blank(ls[e+1]) && !blockStart.MatchString(ls[e+1]) && !setextAny.MatchString(ls[e+1]) {
			e++
		}
		if e+1 < len(ls) && setextAny.MatchString(ls[e+1]) {
			// A setext heading, not a paragraph.
			k = e + 1
			continue
		}
		return lastChar(ls, starts, e)
	}
	if first >= 0 {
		return lastChar(ls, starts, first)
	}
	if h != nil {
		t := strings.TrimRightFunc(body, unicode.IsSpace)
		rs := []rune(t)
		if len(rs) == 0 {
			return 0
		}
		return u16(string(rs[:len(rs)-1]))
	}
	return 0
}
