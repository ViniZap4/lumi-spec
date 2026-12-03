package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The dates family (vectors/dates/cases.json, SPEC-DATES) run against the
// reference reader. TS and Swift run the same file.

type datesVectors struct {
	Tokens []struct {
		Name   string `json:"name"`
		Line   string `json:"line"`
		Tokens []struct {
			Field, Form, Value string
			Start, End         int
		} `json:"tokens"`
		Dates Dates `json:"dates"`
	} `json:"tokens"`
	Frontmatter []struct {
		Name  string         `json:"name"`
		Meta  map[string]any `json:"meta"`
		Dates Dates          `json:"dates"`
	} `json:"frontmatter"`
	Recurrence []struct {
		Rule  string      `json:"rule"`
		OK    bool        `json:"ok"`
		RRule *string     `json:"rrule"`
		Next  [][2]string `json:"next"`
	} `json:"recurrence"`
	Occurrence []struct {
		Name   string  `json:"name"`
		Line   string  `json:"line"`
		Today  string  `json:"today"`
		Expect *string `json:"expect"`
	} `json:"occurrence"`
	Daily []struct {
		Name   string      `json:"name"`
		Config DailyConfig `json:"config"`
		Date   *string     `json:"date"`
		Path   string      `json:"path"`
		Parse  string      `json:"parse"`
	} `json:"daily"`
	Template []struct {
		Name, Template, Date, Format, Title, Expect string
	} `json:"template"`
}

func TestDatesVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "dates", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v datesVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Tokens {
		t.Run("tokens/"+c.Name, func(t *testing.T) {
			got := ParseDateTokens(c.Line)
			if len(got) != len(c.Tokens) {
				t.Fatalf("tokens: got %+v, want %+v", got, c.Tokens)
			}
			for i, w := range c.Tokens {
				g := got[i]
				gs, ge := Utf16Len(c.Line[:g.Start]), Utf16Len(c.Line[:g.End])
				if g.Field != w.Field || g.Form != w.Form || g.Value != w.Value || gs != w.Start || ge != w.End {
					t.Errorf("token %d: got %s/%s %q [%d,%d), want %s/%s %q [%d,%d)", i, g.Field, g.Form, g.Value, gs, ge, w.Field, w.Form, w.Value, w.Start, w.End)
				}
			}
			if d := DatesOf(c.Line); d != c.Dates {
				t.Errorf("dates: got %+v, want %+v", d, c.Dates)
			}
		})
	}
	for _, c := range v.Frontmatter {
		if d := FrontmatterDates(c.Meta); d != c.Dates {
			t.Errorf("%s: got %+v, want %+v", c.Name, d, c.Dates)
		}
	}
	for _, c := range v.Recurrence {
		r, ok := ParseRecurrence(c.Rule)
		if ok != c.OK {
			t.Errorf("rule %q: ok=%v", c.Rule, ok)
			continue
		}
		if !ok {
			continue
		}
		if c.RRule != nil && r.RRule() != *c.RRule {
			t.Errorf("rule %q: rrule %q, want %q", c.Rule, r.RRule(), *c.RRule)
		}
		for _, p := range c.Next {
			from, _ := parseDay(p[0])
			if got := r.Next(from).Format("2006-01-02"); got != p[1] {
				t.Errorf("rule %q from %s: %s, want %s", c.Rule, p[0], got, p[1])
			}
		}
	}
	for _, c := range v.Occurrence {
		got, ok := nextOccurrenceLines([]string{c.Line}, c.Today)
		switch {
		case c.Expect == nil && ok:
			t.Errorf("%s: want no occurrence, got %q", c.Name, got[0])
		case c.Expect != nil && !ok:
			t.Errorf("%s: no occurrence", c.Name)
		case c.Expect != nil && got[0] != *c.Expect:
			t.Errorf("%s:\n got %q\nwant %q", c.Name, got[0], *c.Expect)
		}
	}
	for _, c := range v.Daily {
		if c.Path != "" {
			if got := DailyPath(*c.Date, c.Config); got != c.Path {
				t.Errorf("%s: path %q, want %q", c.Name, got, c.Path)
			}
			if d, ok := DailyDate(c.Path, c.Config); !ok || d != *c.Date {
				t.Errorf("%s: DailyDate(%q) = %q %v", c.Name, c.Path, d, ok)
			}
		}
		if c.Parse != "" {
			d, ok := DailyDate(c.Parse, c.Config)
			want := ""
			if c.Date != nil {
				want = *c.Date
			}
			if d != want || ok != (c.Date != nil) {
				t.Errorf("%s: DailyDate(%q) = %q %v, want %q", c.Name, c.Parse, d, ok, want)
			}
		}
	}
	for _, c := range v.Template {
		if got := RenderDailyTemplate(c.Template, c.Date, c.Format, c.Title); got != c.Expect {
			t.Errorf("%s: %q", c.Name, got)
		}
	}
}

// FuzzDateTokens: the reader never panics, tokens are ordered, disjoint
// and on rune boundaries, and a recurring line's next occurrence never
// panics either.
func FuzzDateTokens(f *testing.F) {
	for _, s := range []string{"- [ ] a 📅 2026-12-10 🔁 every week (@2026-12-10 09:00)", "[due:: 2026-12-10T14:00] @{2026-01-31} @@{9:05}", "due:: 2026-12-10", "🔁 every monday, friday when done ⏳ 2026-02-28 ^x1"} {
		f.Add(s, "2026-12-02")
	}
	f.Fuzz(func(t *testing.T, line, today string) {
		last := 0
		for _, tk := range ParseDateTokens(line) {
			if tk.Start < last || tk.End < tk.Start || tk.End > len(line) || !boundary(line, tk.Start) || !boundary(line, tk.End) {
				t.Fatalf("bad token %+v in %q", tk, line)
			}
			last = tk.End
		}
		_ = DatesOf(line)
		if ValidDate(today) {
			_, _ = nextOccurrenceLines([]string{line}, today)
		}
	})
}
