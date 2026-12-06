package main

import (
	"fmt"
	"reflect"

	"github.com/ViniZap4/lumi-spec/go/reading"
)

// ---- ORP ----

func orpCases() {
	type oc struct {
		Name   string `json:"name"`
		Text   string `json:"text"`
		Expect int    `json:"expect"`
	}
	hand := []struct {
		name, text string
		want       int
	}{
		{"len-1", "a", 0}, {"len-2", "ab", 1}, {"len-5", "cinco", 1}, {"len-6", "casaco", 2}, {"len-9", "palavrona", 2},
		{"len-10", "palavrinha", 3}, {"len-13", "inconstitucio", 3}, {"len-14", "inconstitucion", 4}, {"len-30", "inconstitucionalissimamente", 4},
		{"leading-quote-and-paren", "\"(olá", 3}, {"leading-guillemet-trailing-comma", "«olá»,", 2},
		{"only-quote-keeps-all", "\"", 0}, {"only-openers-keep-all", "(((", 1}, {"dash", "—", 0},
		{"combining-accent", "ée", 1}, {"emoji", "😀", 0}, {"zwj-family-and-letter", "👨‍👩‍👧x", 1},
		{"flags", "🇧🇷🇧🇷", 1}, {"cjk", "日本", 1}, {"digits", "123456", 2}, {"accents-nfc", "ação", 1},
	}
	var out []oc
	for _, h := range hand {
		if got := reading.ORP(h.text); got != h.want {
			fail("orp/%s: want %d got %d", h.name, h.want, got)
		}
		out = append(out, oc{h.name, h.text, h.want})
	}
	write("orp.cases.json", m{"reading": 1, "suite": "orp", "title": "Optimal recognition point: grapheme index within the token (SPEC-LEITURA §3.2)", "cases": out})
}

// ---- delay ----

func delayCases() {
	type dc struct {
		Name      string `json:"name"`
		Text      string `json:"text"`
		Kind      string `json:"kind"`
		Pause     string `json:"pause"`
		Config    cfgT   `json:"config"`
		RampIndex int    `json:"ramp_index"`
		Expect    int    `json:"expect"`
	}
	c := func(f func(*cfgT)) cfgT { return cfg(f) }
	wpm := func(w int) cfgT { return c(func(x *cfgT) { x.WPM = w }) }
	scale := func(s float64) cfgT { return c(func(x *cfgT) { x.PauseScale = s }) }
	ramp := func(w, mx int) cfgT {
		return c(func(x *cfgT) { x.WPM, x.Ramp, x.RampMax = w, true, mx })
	}
	long30 := "abcdefghijklmnopqrstuvwxyzabcd"
	hand := []dc{
		{"word-250", "casa", "word", "none", wpm(250), 0, 240},
		{"word-60", "casa", "word", "none", wpm(60), 0, 1000},
		{"word-900", "casa", "word", "none", wpm(900), 0, 67},
		{"wpm-clamped-high", "casa", "word", "none", wpm(1000), 0, 67},
		{"wpm-clamped-low", "casa", "word", "none", wpm(30), 0, 1000},
		{"length-14", "inconstitucion", "word", "none", wpm(250), 0, 317},
		{"length-capped", long30, "word", "none", wpm(250), 0, 384},
		{"length-6-no-bonus", "casaco", "word", "none", wpm(250), 0, 240},
		{"number", "3.14", "number", "none", wpm(250), 0, 312},
		{"code", "x", "code", "none", wpm(250), 0, 432},
		{"math", "x^2", "math", "none", wpm(250), 0, 432},
		{"clause", "mundo,", "word", "clause", wpm(250), 0, 360},
		{"sentence", "fim.", "word", "sentence", wpm(250), 0, 528},
		{"soft", "fim", "word", "soft", wpm(250), 0, 576},
		{"paragraph", "fim.", "word", "paragraph", wpm(250), 0, 720},
		{"punct-token-clause", "—", "punct", "clause", wpm(250), 0, 360},
		{"leading-quote-not-counted", "\"casa\"", "word", "none", wpm(250), 0, 240},
		{"marker-is-free", "•", "marker", "none", wpm(250), 0, 0},
		{"scale-0", "fim.", "word", "sentence", scale(0), 0, 240},
		{"scale-half", "fim.", "word", "sentence", scale(0.5), 0, 384},
		{"scale-2", "fim.", "word", "sentence", scale(2), 0, 816},
		{"scale-2-paragraph", "fim.", "word", "paragraph", scale(2), 0, 1200},
		{"scale-does-not-touch-length", "inconstitucion", "word", "none", scale(0), 0, 317},
		{"ramp-start", "a", "word", "none", ramp(200, 0), 0, 300},
		{"ramp-quarter", "a", "word", "none", ramp(200, 0), 30, 267},
		{"ramp-half", "a", "word", "none", ramp(250, 0), 60, 192},
		{"ramp-full", "a", "word", "none", ramp(200, 0), 120, 200},
		{"ramp-held", "a", "word", "none", ramp(200, 0), 500, 200},
		{"ramp-explicit-max", "a", "word", "none", ramp(200, 400), 120, 150},
		{"ramp-max-below-wpm", "a", "word", "none", ramp(300, 200), 120, 200},
		{"ramp-capped-900", "a", "word", "none", ramp(800, 0), 120, 67},
		{"ramp-explicit-max-capped", "a", "word", "none", ramp(500, 1000), 120, 67},
		{"ramp-off-ignores-index", "a", "word", "none", wpm(200), 100, 300},
		{"ramp-with-sentence", "fim.", "word", "sentence", ramp(200, 0), 120, 440},
	}
	for _, h := range hand {
		got := reading.TokenDelay(h.Text, h.Kind, h.Pause, reading.EffectiveWPM(h.Config, h.RampIndex), h.Config.PauseScale)
		if got != h.Expect {
			fail("delay/%s: want %d got %d", h.Name, h.Expect, got)
		}
	}
	type hc struct {
		Name       string  `json:"name"`
		MS         int     `json:"ms"`
		PauseScale float64 `json:"pause_scale"`
		Expect     int     `json:"expect"`
	}
	holds := []hc{
		{"h1-before", 700, 1, 700}, {"h1-after-half", 400, 0.5, 200}, {"h1-before-half", 700, 0.5, 350}, {"quarter-200", 200, 0.25, 50},
		{"quarter-300", 300, 0.25, 75}, {"quarter-600", 600, 0.25, 150}, {"quarter-700", 700, 0.25, 175}, {"zero", 700, 0, 0},
		{"double", 700, 2, 1400}, {"three-quarters-300", 300, 0.75, 225}, {"1.75-200", 200, 1.75, 350},
	}
	for _, h := range holds {
		if got := reading.HoldMS(h.MS, h.PauseScale); got != h.Expect {
			fail("hold/%s: want %d got %d", h.Name, h.Expect, got)
		}
	}
	write("delay.cases.json", m{"reading": 1, "suite": "delay", "title": "Token delay, speed ramp and scaled holds (SPEC-LEITURA §3.3, §3.4)", "cases": hand, "holds": holds})
}

// ---- timeline and time left ----

func etaCases() {
	type ec struct {
		Name      string `json:"name"`
		Desc      string `json:"desc"`
		Config    cfgT   `json:"config"`
		Tree      m      `json:"tree"`
		From      int    `json:"from"`
		RampIndex int    `json:"ramp_index"`
		Expect    struct {
			Steps []reading.Step `json:"steps,omitempty"`
			MS    int            `json:"ms"`
			Shown int            `json:"shown_s"`
			Read  int            `json:"read"`
			Total int            `json:"total"`
		} `json:"expect"`
	}
	text := "Olá mundo, isto é um teste."
	chunk := func(n int) cfgT { return cfg(func(c *cfgT) { c.Chunk = n }) }
	long := []m{}
	for i := 0; i < 5; i++ {
		long = append(long, PT(words(120, "palavra")))
	}
	type h struct {
		name, desc string
		c          cfgT
		tree       m
		from, ramp int
		steps      []string
		ms, shown  int
		omit       bool
	}
	hand := []h{
		{"chunk-1", "every token its own step; pauses are part of the delay", def0(), D(PT(text)), 0, 0,
			[]string{"chunk:0-1:0:240", "chunk:1-2:1:360", "chunk:2-3:2:240", "chunk:3-4:3:240", "chunk:4-5:4:240", "chunk:5-6:5:720"}, 2040, 10, false},
		{"chunk-2", "two tokens at 0.85, never across a clause mark", chunk(2), D(PT(text)), 0, 0,
			[]string{"chunk:0-2:1:510", "chunk:2-4:2:408", "chunk:4-6:5:816"}, 1734, 10, false},
		{"chunk-4", "up to four tokens at 0.614125", chunk(4), D(PT(text)), 0, 0,
			[]string{"chunk:0-2:1:510", "chunk:2-6:5:884"}, 1394, 10, false},
		{"chunk-3-atoms-alone", "code and math tokens are always alone in a chunk", chunk(3), D(P(T("use "), CodeSpan("a b"), T(" ok"))), 0, 0,
			[]string{"chunk:0-1:0:240", "chunk:1-2:1:432", "chunk:2-3:2:720"}, 1392, 10, false},
		{"chunk-stops-at-soft-break", "a soft pause ends the chunk", chunk(4), D(P(T("a"), Br(), T("b c"))), 0, 0,
			[]string{"chunk:0-1:0:576", "chunk:1-3:1:816"}, 1392, 10, false},
		{"chunk-orp-longest", "the chunk's ORP is on its longest token", chunk(2), D(PT("um casaco")), 0, 0,
			[]string{"chunk:0-2:1:816"}, 816, 10, false},
		{"from-middle", "time left from segment 2", def0(), D(PT(text)), 2, 0,
			[]string{"chunk:2-3:2:240", "chunk:3-4:3:240", "chunk:4-5:4:240", "chunk:5-6:5:720"}, 1440, 10, false},
		{"past-the-end", "nothing left", def0(), D(PT(text)), 99, 0, nil, 0, 0, false},
		{"ramp-from-start", "the ramp lengthens the speed token by token", cfg(func(c *cfgT) { c.WPM, c.Ramp = 200, true }), D(PT("a b c d")), 0, 0,
			[]string{"chunk:0-1:0:300", "chunk:1-2:1:299", "chunk:2-3:2:298", "chunk:3-4:3:889"}, 1786, 10, false},
		{"ramp-already-full", "ramp index 120 or more is full speed", cfg(func(c *cfgT) { c.WPM, c.Ramp = 200, true }), D(PT("a b c d")), 0, 120,
			[]string{"chunk:0-1:0:200", "chunk:1-2:1:200", "chunk:2-3:2:200", "chunk:3-4:3:600"}, 1200, 10, false},
		{"pause-scale-0", "no pauses: every token one base delay", cfg(func(c *cfgT) { c.PauseScale = 0 }), D(PT(text)), 0, 0,
			[]string{"chunk:0-1:0:240", "chunk:1-2:1:240", "chunk:2-3:2:240", "chunk:3-4:3:240", "chunk:4-5:4:240", "chunk:5-6:5:240"}, 1440, 10, false},
		{"structure", "holds, markers and units count; markers are free", cfg(func(c *cfgT) { c.WPM = 100 }),
			D(H(1, T("Oi")), List(false, true, Item(PT("a"))), CodeB("x", "y"), PT("fim")), 0, 0,
			[]string{"hold:0-1:-1:700", "chunk:1-2:1:600", "hold:2-3:-1:400", "marker:3-4:-1:0", "chunk:4-5:4:1440", "unit:5-6:-1:600", "chunk:6-7:6:1800"}, 5540, 10, false},
		{"shown-minutes", "over 10 minutes the shown value is whole minutes rounded up", cfg(func(c *cfgT) { c.WPM = 60 }), D(long...), 0, 0, nil, 634400, 660, true},
	}
	var out []ec
	for _, x := range hand {
		p := reading.Build(toDoc(x.tree), x.c)
		st := reading.Timeline(p, x.c, x.from, x.ramp)
		var got []string
		for _, s := range st {
			got = append(got, fmt.Sprintf("%s:%d-%d:%d:%d", s.Kind, s.From, s.To, s.ORP, s.MS))
		}
		ms, shown := reading.TimeLeft(p, x.c, x.from, x.ramp)
		if !x.omit && !reflect.DeepEqual(got, x.steps) {
			fail("eta/%s steps:\n  want %q\n  got  %q", x.name, x.steps, got)
		}
		if ms != x.ms || shown != x.shown {
			fail("eta/%s: want %d/%d got %d/%d", x.name, x.ms, x.shown, ms, shown)
		}
		sum := 0
		for _, s := range st {
			sum += s.MS
		}
		if sum != ms {
			fail("eta/%s: steps sum %d != %d", x.name, sum, ms)
		}
		c := ec{Name: x.name, Desc: x.desc, Config: x.c, Tree: x.tree, From: x.from, RampIndex: x.ramp}
		if !x.omit {
			c.Expect.Steps = st
		}
		c.Expect.MS, c.Expect.Shown = ms, shown
		c.Expect.Read, c.Expect.Total = reading.Progress(p, x.from)
		out = append(out, c)
	}
	write("eta.cases.json", m{"reading": 1, "suite": "eta", "title": "Timeline (chunks, holds, units), progress and time left (SPEC-LEITURA §3.2, §3.5)", "cases": out})
}

func def0() cfgT { return cfg(nil) }

// ---- resume ----

func resumeCases() {
	type rc struct {
		Name   string         `json:"name"`
		Desc   string         `json:"desc"`
		Tree   m              `json:"tree"`
		Anchor reading.Anchor `json:"anchor"`
		Expect struct {
			Step int `json:"step"`
			Seg  int `json:"seg"`
		} `json:"expect"`
	}
	a := D(H(1, T("Título")), PT("Primeiro parágrafo aqui."), PT("Segundo parágrafo."), CodeB("go", "x"),
		List(false, true, Item(PT("item um")), Item(PT("item dois"))), Callout("none", "Dica", PT("corpo da dica")))
	body := func(c ...m) m { return D(c...) }
	h1 := H(1, T("Título"))
	p1 := PT("Primeiro parágrafo aqui.")
	p2 := PT("Segundo parágrafo.")
	code := CodeB("go", "x")
	list := List(false, true, Item(PT("item um")), Item(PT("item dois")))
	call := Callout("none", "Dica", PT("corpo da dica"))
	build := func(t m) *reading.Plan { return reading.Build(toDoc(t), def0()) }
	type h struct {
		name, desc string
		old        m
		seg        int
		neu        m
		step, want int
	}
	x := D(PT("igual"), PT("igual"), PT("fim"))
	hand := []h{
		{"unchanged-mid-paragraph", "same tree: step 1, same token", a, 4, a, 1, 4},
		{"unchanged-nested-list", "a token inside a list item", a, 14, a, 1, 14},
		{"unchanged-heading-hold", "offset 0 of a heading lands on its first segment", a, 0, a, 1, 0},
		{"unchanged-paragraph-start", "offset 0 lands on the block's first segment", a, 3, a, 1, 3},
		{"unchanged-callout-title", "the title block has path [i,-1]", a, 15, a, 1, 15},
		{"unchanged-unit", "a code unit", a, 8, a, 1, 8},
		{"block-inserted-before", "same hash, new path: step 2", a, 4, body(PT("Novo"), h1, p1, p2, code, list, call), 2, 5},
		{"blocks-reordered", "paragraphs swapped: step 2", a, 4, body(h1, p2, p1, code, list, call), 2, 6},
		{"duplicate-hash-takes-first", "two identical paragraphs: the first one wins in step 2", x, 1, D(PT("igual"), PT("x"), PT("igual")), 2, 0},
		{"block-edited", "same path, new hash: offset kept", a, 4, body(h1, PT("Primeiro parágrafo mudou bastante agora."), p2, code, list, call), 3, 4},
		{"block-edited-later-token", "first token at or after the old offset", a, 5, body(h1, PT("Primeiro parágrafo mudou bastante agora."), p2, code, list, call), 3, 5},
		{"block-shrunk", "offset past the new length: the next block", a, 5, body(h1, PT("Curto"), p2, code, list, call), 3, 4},
		{"unit-edited", "a code block that changed: its unit", a, 8, body(h1, p1, p2, CodeB("go", "y"), list, call), 3, 8},
		{"block-deleted", "the nearest preceding block", a, 8, body(h1, p1, p2), 4, 6},
		{"nested-block-deleted", "a deleted list item falls back to the item before it", a, 14, body(h1, p1, p2, code, List(false, true, Item(PT("item um"))), call), 4, 10},
		{"everything-deleted", "an empty note: the start", a, 4, D(), 5, 0},
	}
	var out []rc
	for _, x := range hand {
		op := build(x.old)
		anchor := reading.AnchorFor(op, x.seg)
		np := build(x.neu)
		step, seg := reading.Resolve(np, anchor)
		if step != x.step || seg != x.want {
			fail("resume/%s: want step %d seg %d got %d/%d", x.name, x.step, x.want, step, seg)
		}
		c := rc{Name: x.name, Desc: x.desc, Tree: x.neu, Anchor: anchor}
		c.Expect.Step, c.Expect.Seg = step, seg
		out = append(out, c)
	}
	write("resume.cases.json", m{"reading": 1, "suite": "resume", "title": "Resume anchors resolved on a changed tree (SPEC-LEITURA §3.7)", "cases": out})
}
