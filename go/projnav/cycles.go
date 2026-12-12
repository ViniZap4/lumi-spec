package projnav

import (
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// Cycle is what the ruler and the picker read of a cycle note
// (SPEC-PROJECTS-V2 §3.3) plus its points from cycle.report: Done is the
// velocity (Σ est of its issues closed by its end), Planned the Σ est
// planned into it. Start and End are YYYY-MM-DD or empty. Path is the
// canonical book-relative path (SPEC-PROJECTS-V2 §3.4), the cycle's
// identity in history entries and the web hash.
type Cycle struct {
	Path    string   `json:"path"`
	Title   string   `json:"title,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
	Start   string   `json:"start,omitempty"`
	End     string   `json:"end,omitempty"`
	Status  string   `json:"status,omitempty"`
	Goal    string   `json:"goal,omitempty"`
	Done    float64  `json:"done,omitempty"`
	Planned float64  `json:"planned,omitempty"`
}

// Name is the display name: the title, else the file stem.
func (c Cycle) Name() string {
	if t := strings.TrimSpace(c.Title); t != "" {
		return t
	}
	return Stem(c.Path)
}

// Stem is a path's file name without its extension.
func Stem(p string) string {
	b := path.Base(p)
	return strings.TrimSuffix(b, path.Ext(b))
}

// State is the cycle's status, read tolerantly: active and closed as
// written, anything else (missing, unknown, hand-edited) is planned.
func (c Cycle) State() string {
	switch strings.ToLower(strings.TrimSpace(c.Status)) {
	case "active":
		return "active"
	case "closed":
		return "closed"
	}
	return "planned"
}

// Under reports a closed cycle that delivered under 80 % of its plan.
func (c Cycle) Under() bool {
	return c.State() == "closed" && c.Planned > 0 && c.Done < 0.8*c.Planned
}

// Order is the ruler order (§6.1): by start ascending, then by name in
// natural order (digit runs compare as numbers); cycles without a start
// come last, by name. It returns a sorted copy.
func Order(cs []Cycle) []Cycle {
	out := append([]Cycle(nil), cs...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Start == "") != (b.Start == "") {
			return b.Start == ""
		}
		if a.Start != b.Start {
			return a.Start < b.Start
		}
		return NaturalLess(a.Name(), b.Name())
	})
	return out
}

// NaturalLess compares names with digit runs as numbers ("S9" < "S10"),
// then byte order as the tie-break.
func NaturalLess(a, b string) bool {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if isDigit(a[i]) && isDigit(b[j]) {
			si, sj := i, j
			for i < len(a) && isDigit(a[i]) {
				i++
			}
			for j < len(b) && isDigit(b[j]) {
				j++
			}
			x := strings.TrimLeft(a[si:i], "0")
			y := strings.TrimLeft(b[sj:j], "0")
			if len(x) != len(y) {
				return len(x) < len(y)
			}
			if x != y {
				return x < y
			}
			continue
		}
		if a[i] != b[j] {
			return a[i] < b[j]
		}
		i++
		j++
	}
	if len(a)-i != len(b)-j {
		return len(a)-i < len(b)-j
	}
	return a < b
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// DefaultIndex is the cycle Ciclo opens on and `g a` falls back to
// (§6.2): the active cycle (the last in order when several claim it), else
// the first dated planned cycle, else the last closed, else the first
// undated planned one. -1 with no cycles. ordered is in Order.
func DefaultIndex(ordered []Cycle) int {
	if i := ActiveIndex(ordered); i >= 0 {
		return i
	}
	for i, c := range ordered {
		if c.State() == "planned" && c.Start != "" {
			return i
		}
	}
	for i := len(ordered) - 1; i >= 0; i-- {
		if ordered[i].State() == "closed" {
			return i
		}
	}
	for i, c := range ordered {
		if c.State() == "planned" {
			return i
		}
	}
	return -1
}

// ActiveIndex is the active cycle (the last in order when several claim
// it), -1 when none is.
func ActiveIndex(ordered []Cycle) int {
	for i := len(ordered) - 1; i >= 0; i-- {
		if ordered[i].State() == "active" {
			return i
		}
	}
	return -1
}

// Tick is how one cycle draws on the ruler (§6.1).
type Tick struct {
	Height float64 `json:"height"` // 0..1 of the track height
	Tone   string  `json:"tone"`   // primary | warning | muted (theme tone names)
	Style  string  `json:"style"`  // solid | outline (planned) | dotted (no start)
	Under  bool    `json:"under,omitempty"`
}

// FloorHeight keeps an empty cycle visible.
const FloorHeight = 0.18

// MaxPoints is the scale of the tick heights: the largest done or planned
// points of any cycle in the book.
func MaxPoints(cs []Cycle) float64 {
	m := 0.0
	for _, c := range cs {
		m = math.Max(m, math.Max(c.Done, c.Planned))
	}
	return m
}

// TickOf draws one cycle: height = its points (planned points for a
// planned cycle, done points otherwise) over max, with a floor, rounded to
// three decimals; tone primary for the active cycle (active: it is the one
// ActiveIndex picks; another cycle that also says active is muted),
// warning for a closed one under 80 % of plan, muted otherwise; style
// dotted without a start, outline for planned, else solid.
func TickOf(c Cycle, max float64, active bool) Tick {
	pts := c.Done
	if c.State() == "planned" {
		pts = c.Planned
	}
	h := FloorHeight
	if max > 0 {
		h = math.Max(FloorHeight, pts/max)
	}
	t := Tick{Height: round(h, 3), Tone: "muted", Style: "solid", Under: c.Under()}
	switch {
	case active:
		t.Tone = "primary"
	case t.Under:
		t.Tone = "warning"
	}
	switch {
	case c.Start == "":
		t.Style = "dotted"
	case c.State() == "planned":
		t.Style = "outline"
	}
	return t
}

func round(x float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(x*p) / p
}

// NotFound is a refused jump: no cycle answers the number. First and Last
// are the display names of the first and last cycles in order, for the
// notice; both are empty when the book has no cycles.
type NotFound struct {
	First string `json:"first"`
	Last  string `json:"last"`
}

func notFound(ordered []Cycle) *NotFound {
	if len(ordered) == 0 {
		return &NotFound{}
	}
	return &NotFound{First: ordered[0].Name(), Last: ordered[len(ordered)-1].Name()}
}

// Notice is the margin notice of a refused jump to cycle n, in pt-BR or en:
// "ciclo 42 não existe (S1–S120)" / "cycle 42 does not exist (S1–S120)",
// and "nenhum ciclo neste livro" / "no cycles in this book" without cycles.
// Clients take the strings from their catalogs; this pins the shape.
func Notice(lang string, n int, nf *NotFound) string {
	en := lang == "en"
	if nf.First == "" {
		if en {
			return "no cycles in this book"
		}
		return "nenhum ciclo neste livro"
	}
	rng := " (" + nf.First + "–" + nf.Last + ")"
	if nf.First == nf.Last {
		rng = " (" + nf.First + ")"
	}
	if en {
		return "cycle " + strconv.Itoa(n) + " does not exist" + rng
	}
	return "ciclo " + strconv.Itoa(n) + " não existe" + rng
}

// Number is the cycle number a display name carries: the run of ASCII
// digits that ends it, when that run starts the name or follows a letter
// or a space ("S42" → 42, "2026 sem 7" → 7, "42" → 42). A run after any
// other character is part of a date or code and is not a number
// ("Sprint 2026-12-07", "v1.2", "S_3"); so is a run of more than 9 digits.
func Number(name string) (int, bool) {
	name = strings.TrimSpace(name)
	i := len(name)
	for i > 0 && isDigit(name[i-1]) {
		i--
	}
	if i == len(name) || len(name)-i > 9 {
		return 0, false
	}
	if i > 0 {
		r, _ := utf8.DecodeLastRuneInString(name[:i])
		if !unicode.IsLetter(r) && !unicode.IsSpace(r) {
			return 0, false
		}
	}
	n, err := strconv.Atoi(name[i:])
	return n, err == nil
}

// ResolveNumber is the cycle `g42⏎`, `:ciclo 42` and a count + `c` reach
// (§6.3): the cycle whose display name carries that Number (the last in
// order when several do). Only when no cycle name in the book carries a
// number does n mean the n-th cycle in order (1-based). Otherwise
// NotFound.
func ResolveNumber(ordered []Cycle, n int) (int, *NotFound) {
	numbered := false
	for i := len(ordered) - 1; i >= 0; i-- {
		k, ok := Number(ordered[i].Name())
		if ok && k == n {
			return i, nil
		}
		numbered = numbered || ok
	}
	if !numbered && n >= 1 && n <= len(ordered) {
		return n - 1, nil
	}
	return -1, notFound(ordered)
}

// ResolveName is the cycle `:ciclo <name>` reaches: the text compared
// trimmed, case- and accent-insensitively with the display name, the file
// stem and each alias (the last in order when several match). false means
// the command line opens the picker with the text as its query instead.
func ResolveName(ordered []Cycle, name string) (int, bool) {
	want := ops.FoldStatus(name)
	for i := len(ordered) - 1; i >= 0; i-- {
		c := ordered[i]
		for _, k := range append([]string{c.Name(), Stem(c.Path)}, c.Aliases...) {
			if ops.FoldStatus(k) == want {
				return i, true
			}
		}
	}
	return -1, false
}

// Ticks draws every cycle of ordered (Order) against the book's MaxPoints,
// with only ActiveIndex's cycle as the active one.
func Ticks(ordered []Cycle) []Tick {
	max, act := MaxPoints(ordered), ActiveIndex(ordered)
	out := make([]Tick, len(ordered))
	for i, c := range ordered {
		out[i] = TickOf(c, max, i == act)
	}
	return out
}
