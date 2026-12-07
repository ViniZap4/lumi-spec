package main

import (
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// rank.json: SPEC-PROJECTS-V2 §5. Expected strings come from an
// independent implementation of the §5 algorithm (a few lines of Python
// over the same alphabet), not from rank.go.

type between struct {
	Name   string  `json:"name"`
	A      string  `json:"a"`
	B      string  `json:"b"`
	Key    string  `json:"key"`
	Expect *string `json:"expect"`
}

func s(v string) *string { return &v }

func rankFile() any {
	valid := []map[string]any{}
	for _, c := range []struct {
		r string
		w bool
	}{{"M", true}, {"a1", true}, {"0V", true}, {"Um8", true}, {strings.Repeat("z", 64), true}, {"", false}, {"a0", false}, {"0", false},
		{"a-b", false}, {"a b", false}, {strings.Repeat("z", 65), false}, {"ç", false}} {
		if got := ops.ValidRank(c.r); got != c.w {
			fail("valid %q: got %v want %v", c.r, got, c.w)
		}
		valid = append(valid, map[string]any{"rank": c.r, "expect": c.w})
	}

	bt := []between{
		{"empty-book", "", "", "", s("M")},
		{"empty-book-jitter-by-key", "", "", "LUMI-41", s("g")},
		{"after-everything", "M", "", "", s("k")},
		{"before-everything", "", "M", "", s("7")},
		{"adjacent-digits-grow-one-char", "M", "N", "", s("MM")},
		{"a-prefix-of-b-never-ends-in-zero", "a", "a1", "", s("a0M")},
		{"a-prefix-of-b-room-after-zero", "a", "a2", "", s("a1")},
		{"after-the-top-digit", "z", "", "", s("zM")},
		{"after-zzz", "zzz", "", "", s("zzzM")},
		{"one-and-two", "1", "2", "", s("1M")},
		{"low-prefix", "0V", "1", "", s("0i")},
		{"before-1", "", "1", "", s("0M")},
		{"before-01-keeps-the-zero-prefix", "", "01", "", s("00M")},
		{"b-is-a-longer-neighbour", "Zz", "a", "", s("ZzM")},
		{"gap-jitter-ISS-1", "A", "Z", "ISS-1", s("L")},
		{"gap-jitter-ISS-2-differs", "A", "Z", "ISS-2", s("I")},
		{"gap-jitter-ISS-3-differs", "A", "Z", "ISS-3", s("J")},
		{"no-free-digit-between-A-and-B", "A", "B", "ISS-1", s("AR")},
		{"almost-adjacent", "Ay", "B", "", s("Az")},
		{"a-after-b", "b", "a", "", nil},
		{"a-equals-b", "a", "a", "", nil},
		{"invalid-a-ends-in-zero", "a0", "b", "", nil},
		{"invalid-b", "a", "b!", "", nil},
	}
	btOut := []between{}
	for _, c := range bt {
		got, err := ops.RankBetween(c.A, c.B, c.Key)
		switch {
		case c.Expect == nil && err == nil:
			fail("rank.between %s: want error, got %q", c.Name, got)
		case c.Expect != nil && (err != nil || got != *c.Expect):
			fail("rank.between %s: got %q (%v), want %q", c.Name, got, err, *c.Expect)
		case c.Expect != nil && (!(c.A == "" || c.A < got) || !(c.B == "" || got < c.B) || !ops.ValidRank(got)):
			fail("rank.between %s: %q is not a valid rank strictly between", c.Name, got)
		}
		btOut = append(btOut, c)
	}

	// growth: replay `inserts` placements, key "k<i>"
	type growth struct {
		Name    string `json:"name"`
		Pattern string `json:"pattern"`
		Lo      string `json:"lo"`
		Hi      string `json:"hi"`
		Inserts int    `json:"inserts"`
		MaxLen  int    `json:"max_len"`
		Final   string `json:"final"`
		Longest int    `json:"longest"`
	}
	grow := func(g growth) (final string, longest int) {
		a, b := g.Lo, g.Hi
		for i := 0; i < g.Inserts; i++ {
			x, err := ops.RankBetween(a, b, "k"+itoa(i))
			if err != nil {
				fail("growth %s: insert %d: %v", g.Name, i, err)
				return
			}
			final = x
			if len(x) > longest {
				longest = len(x)
			}
			switch g.Pattern {
			case "after":
				a = x
			case "before":
				b = x
			case "alternate":
				if i%2 == 0 {
					a = x
				} else {
					b = x
				}
			}
		}
		return
	}
	gs := []growth{
		{Name: "200-inserts-always-after-the-new-rank", Pattern: "after", Lo: "A", Hi: "B", Inserts: 200, MaxLen: 40,
			Final: "Azzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzi", Longest: 37},
		{Name: "200-inserts-always-before-the-new-rank", Pattern: "before", Lo: "A", Hi: "B", Inserts: 200, MaxLen: 40,
			Final: "A000000000000000000000000000000000001", Longest: 37},
		{Name: "200-inserts-alternating-sides", Pattern: "alternate", Lo: "A", Hi: "B", Inserts: 200, MaxLen: 40,
			Final: "ASMXWCc8iDdAcceOgDfNGieEoFHODipABgCHjoG", Longest: 39},
	}
	for _, g := range gs {
		f, l := grow(g)
		if f != g.Final || l != g.Longest || l > g.MaxLen {
			fail("growth %s: got %q longest %d, want %q longest %d (≤ %d)", g.Name, f, l, g.Final, g.Longest, g.MaxLen)
		}
	}

	type respace struct {
		Name   string    `json:"name"`
		Count  int       `json:"count"`
		Lo     string    `json:"lo"`
		Hi     string    `json:"hi"`
		Expect *[]string `json:"expect"`
	}
	z := func(xs ...string) *[]string {
		if xs == nil {
			xs = []string{}
		}
		return &xs
	}
	all61 := []string{}
	for _, c := range "123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" {
		all61 = append(all61, string(c))
	}
	rs := []respace{
		{"three-in-an-empty-book", 3, "", "", z("B", "V", "p")},
		{"five-between-A-and-C", 5, "A", "C", z("AD", "Ab", "B1", "BP", "Bn")},
		{"two-between-a-and-a1", 2, "a", "a1", z("a0G", "a0k")},
		{"61-fill-one-character", 61, "", "", &all61},
		{"62-need-two-characters", 62, "", "", z(zeroV()...)},
		{"after-zz", 3, "zz", "", z("zzB", "zzV", "zzp")},
		{"none", 0, "", "", z()},
		{"reversed-bounds", 2, "b", "a", nil},
		{"invalid-bound", 2, "a0", "", nil},
	}
	rsOut := []respace{}
	for _, c := range rs {
		got, ok := ops.RankRespace(c.Count, c.Lo, c.Hi)
		switch {
		case c.Expect == nil && ok:
			fail("respace %s: want refusal, got %v", c.Name, got)
		case c.Expect != nil && (!ok || len(got) != len(*c.Expect) || !sliceEq(got, *c.Expect)):
			fail("respace %s: got %v %v, want %v", c.Name, got, ok, *c.Expect)
		}
		for i, r := range got {
			if !ops.ValidRank(r) || (i > 0 && got[i-1] >= r) || (c.Lo != "" && r <= c.Lo) || (c.Hi != "" && r >= c.Hi) {
				fail("respace %s: %v is not an increasing run of valid ranks inside the bounds", c.Name, got)
			}
		}
		rsOut = append(rsOut, c)
	}

	type keycmp struct {
		A      string `json:"a"`
		B      string `json:"b"`
		Expect int    `json:"expect"`
	}
	kc := []keycmp{{"LUMI-41", "LUMI-100", -1}, {"LUMI-100", "LUMI-41", 1}, {"LUMI-7", "LUMI-7", 0}, {"API-9", "LUMI-1", -1},
		{"LUMI-2", "LUMI-02", 1}, {"ISS-10", "ISS-9", 1}, {"abc", "abd", -1}, {"X-99999999999999999999", "X-100000000000000000000", -1}}
	for _, c := range kc {
		if got := ops.CompareKeys(c.A, c.B); got != c.Expect {
			fail("keys %s vs %s: got %d want %d", c.A, c.B, got, c.Expect)
		}
	}

	type order struct {
		Name   string     `json:"name"`
		Rows   []orderRow `json:"rows"`
		Expect []string   `json:"expect"`
	}
	ord := []order{
		{"by-rank-bytewise-digits-then-upper-then-lower", []orderRow{{"c", "I-3", "a"}, {"a", "I-1", "Z"}, {"b", "I-2", "9"}}, []string{"b", "a", "c"}},
		{"ties-break-by-key-numerically", []orderRow{{"p100", "LUMI-100", "M"}, {"p41", "LUMI-41", "M"}, {"p9", "LUMI-9", "M"}}, []string{"p9", "p41", "p100"}},
		{"ties-break-by-prefix-bytewise", []orderRow{{"l", "LUMI-1", "M"}, {"a", "API-5", "M"}}, []string{"a", "l"}},
		{"equal-key-breaks-by-path", []orderRow{{"y.md", "I-1", "M"}, {"x.md", "I-1", "M"}}, []string{"x.md", "y.md"}},
		{"rankless-after-every-ranked-by-key", []orderRow{{"n2", "I-2", ""}, {"r", "I-9", "z"}, {"n1", "I-1", ""}}, []string{"r", "n1", "n2"}},
		{"invalid-rank-reads-as-missing", []orderRow{{"bad", "I-1", "a0"}, {"ok", "I-2", "b"}}, []string{"ok", "bad"}},
	}
	for _, c := range ord {
		rows := make([]ops.RankRow, len(c.Rows))
		for i, r := range c.Rows {
			rows[i] = ops.RankRow(r)
		}
		ops.SortRankRows(rows)
		got := []string{}
		for _, r := range rows {
			got = append(got, r.Path)
		}
		if !sliceEq(got, c.Expect) {
			fail("order %s: got %v want %v", c.Name, got, c.Expect)
		}
	}

	type window struct {
		Paths []string `json:"paths"`
		Ranks []string `json:"ranks"`
	}
	type rerank struct {
		Name   string     `json:"name"`
		Rows   []orderRow `json:"rows"`
		Start  int        `json:"start"`
		Limit  int        `json:"limit"`
		Expect []window   `json:"expect"`
	}
	long1, long2, long3 := "Ma1b2c3d4e5f6", "Ma1b2c3d4e5f7", "Ma1b2c3d4e5f8"
	rr := []rerank{
		{"nothing-long", []orderRow{{"a", "I-1", "A"}, {"b", "I-2", "B"}}, 0, 500, []window{}},
		{"one-run-between-short-neighbours", []orderRow{{"a", "I-1", "H"}, {"b", "I-2", long1}, {"c", "I-3", long2}, {"d", "I-4", long3}, {"e", "I-5", "Q"}}, 0, 500,
			[]window{{[]string{"b", "c", "d"}, []string{"J", "M", "O"}}}},
		{"run-at-the-start-has-an-open-lower-bound", []orderRow{{"a", "I-1", long1}, {"b", "I-2", "M"}}, 0, 500,
			[]window{{[]string{"a"}, []string{"B"}}}},
		{"run-at-the-end-has-an-open-upper-bound", []orderRow{{"a", "I-1", "M"}, {"b", "I-2", long1}}, 0, 500,
			[]window{{[]string{"b"}, []string{"g"}}}},
		{"two-runs", []orderRow{{"a", "I-1", long1}, {"b", "I-2", "H"}, {"c", "I-3", long2}}, 0, 500,
			[]window{{[]string{"a"}, []string{"9"}}, {[]string{"c"}, []string{"e"}}}},
		{"limit-cuts-a-run", []orderRow{{"a", "I-1", "H"}, {"b", "I-2", long1}, {"c", "I-3", long2}, {"d", "I-4", "Q"}}, 0, 1,
			[]window{{[]string{"b"}, []string{"K"}}}},
		{"resume-after-a-cursor", []orderRow{{"a", "I-1", "H"}, {"b", "I-2", "K"}, {"c", "I-3", long2}, {"d", "I-4", "Q"}}, 2, 500,
			[]window{{[]string{"c"}, []string{"N"}}}},
	}
	for _, c := range rr {
		got := ops.RerankPlan(toRankRows(c.Rows), c.Start, c.Limit)
		if len(got) != len(c.Expect) {
			fail("rerank %s: got %d windows %v, want %d", c.Name, len(got), got, len(c.Expect))
			continue
		}
		for i, w := range got {
			if !sliceEq(w.Paths, c.Expect[i].Paths) || !sliceEq(w.Ranks, c.Expect[i].Ranks) {
				fail("rerank %s window %d: got %v/%v want %v/%v", c.Name, i, w.Paths, w.Ranks, c.Expect[i].Paths, c.Expect[i].Ranks)
			}
		}
	}
	return map[string]any{"version": 1, "valid": valid, "between": btOut, "growth": gs, "respace": rsOut, "keys": kc, "order": ord, "rerank": rr}
}

func sliceEq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

// zeroV: the 62 ranks "0V".."zV" (one digit then V).
func zeroV() []string {
	out := []string{}
	for _, c := range "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" {
		out = append(out, string(c)+"V")
	}
	return out
}

func toRankRows(in []orderRow) []ops.RankRow {
	out := make([]ops.RankRow, len(in))
	for i, r := range in {
		out[i] = ops.RankRow(r)
	}
	return out
}

// orderRow mirrors ops.RankRow (a local type keeps the literals unkeyed-safe for vet).
type orderRow struct {
	Path string `json:"path"`
	Key  string `json:"key,omitempty"`
	Rank string `json:"rank,omitempty"`
}
