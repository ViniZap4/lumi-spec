// Command genreading writes vectors/reading/{tokens,blocks,orp,delay,eta,resume}.cases.json.
// Hand-written cases state expectations in a compact form (segment
// signatures, ORP indexes, ms, steps); the generator runs the reference model
// (go/reading), refuses to write when they differ, and writes the full output.
// Run from spec/go: go run ./cmd/genreading
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/reading"
)

const dir = "../vectors/reading"

var failed bool

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	failed = true
}

var pending = map[string]any{}

// write queues a file; main flushes the queue only when every hand
// expectation agreed with the reference.
func write(name string, v any) { pending[name] = v }

func flush() {
	for name, v := range pending {
		writeNow(name, v)
	}
}

func writeNow(name string, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(v); err != nil {
		fail("%v", err)
		return
	}
	if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
		fail("%v", err)
	}
}

// ---- tree builders ----

type m = map[string]any

func T(v string) m               { return m{"t": "text", "v": v} }
func Br() m                      { return m{"t": "br"} }
func Em(c ...m) m                { return m{"t": "em", "c": c} }
func Strong(c ...m) m            { return m{"t": "strong", "c": c} }
func Mark(c ...m) m              { return m{"t": "mark", "c": c} }
func CodeSpan(v string) m        { return m{"t": "codespan", "v": v} }
func Math(v string) m            { return m{"t": "math", "v": v, "display": false} }
func Link(href string, c ...m) m { return m{"t": "link", "href": href, "c": c} }
func Wiki(target, alias, heading string) m {
	n := m{"t": "wikilink", "target": target, "embed": false}
	if alias != "" {
		n["alias"] = alias
	}
	if heading != "" {
		n["heading"] = heading
	}
	return n
}
func Tag(v string) m        { return m{"t": "tag", "v": v} }
func Kbd(v string) m        { return m{"t": "kbd", "v": v} }
func Img(alt string) m      { return m{"t": "img", "src": "a.png", "alt": alt} }
func FnRef() m              { return m{"t": "fnref", "id": "1", "n": 1} }
func P(c ...m) m            { return m{"t": "para", "c": c} }
func PT(s string) m         { return P(T(s)) }
func H(level int, c ...m) m { return m{"t": "heading", "level": level, "c": c} }
func CodeB(lang, text string) m {
	return m{"t": "code", "lang": lang, "text": text}
}
func Quote(c ...m) m { return m{"t": "quote", "c": c} }
func Callout(fold, title string, c ...m) m {
	return m{"t": "callout", "kind": "note", "fold": fold, "title": []m{T(title)}, "c": c}
}
func Item(c ...m) m { return m{"t": "item", "c": c} }
func Task(done bool, c ...m) m {
	return m{"t": "item", "c": c, "checked": done}
}
func List(ordered, tight bool, items ...m) m {
	l := m{"t": "list", "ordered": ordered, "tight": tight, "items": items}
	if ordered {
		l["start"] = 1
	}
	return l
}
func Table(head []string, rows ...[]string) m {
	cell := func(s string) []m { return []m{T(s)} }
	h := []any{}
	for _, c := range head {
		h = append(h, cell(c))
	}
	al := []string{}
	for range head {
		al = append(al, "none")
	}
	rs := []any{}
	for _, r := range rows {
		row := []any{}
		for _, c := range r {
			row = append(row, cell(c))
		}
		rs = append(rs, row)
	}
	return m{"t": "table", "align": al, "head": h, "rows": rs}
}
func EmbedImg(kind, alt string) m {
	return m{"t": "embed", "kind": kind, "src": "a.png", "alt": alt}
}
func EmbedNote(target string, c ...m) m {
	e := m{"t": "embed", "kind": "note", "target": target}
	if len(c) > 0 {
		e["c"] = c
	}
	return e
}
func Footnotes(text string) m {
	return m{"t": "footnotes", "items": []m{{"id": "1", "n": 1, "c": []m{T(text)}}}}
}
func Hr() m   { return m{"t": "hr"} }
func Html() m { return m{"t": "html"} }
func D(c ...m) m {
	if c == nil {
		c = []m{}
	}
	return m{"t": "doc", "frontmatter": nil, "c": c}
}

func toDoc(tree m) reading.Doc {
	b, _ := json.Marshal(tree)
	var d reading.Doc
	if err := json.Unmarshal(b, &d); err != nil {
		panic(err)
	}
	return d
}

type cfgT = reading.Config

func cfg(f func(*cfgT)) cfgT {
	c := reading.DefaultConfig()
	if f != nil {
		f(&c)
	}
	return c
}

func sig(s reading.Seg) string {
	switch {
	case s.Seg == "token" && s.Kind == "marker":
		return "marker:" + s.Text
	case s.Seg == "token":
		return s.Text + "|" + s.Kind + "|" + s.Pause
	case s.Seg == "hold":
		return fmt.Sprintf("hold:%d:%s", s.MS, s.At)
	}
	return fmt.Sprintf("unit:%s:%d", s.Unit, s.MS)
}

// ---- plan cases (tokens, blocks) ----

type planCase struct {
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Config cfgT   `json:"config"`
	Tree   m      `json:"tree"`
	Expect struct {
		Segments []reading.Seg `json:"segments"`
		Tokens   int           `json:"tokens"`
	} `json:"expect"`
	sig []string
}

func plan(name, desc string, c cfgT, tree m, sigs ...string) planCase {
	return planCase{Name: name, Desc: desc, Config: c, Tree: tree, sig: sigs}
}

func runPlans(file, title string, cs []planCase) {
	seen := map[string]bool{}
	for i := range cs {
		c := &cs[i]
		if seen[c.Name] {
			fail("%s: duplicate %s", file, c.Name)
		}
		seen[c.Name] = true
		p := reading.Build(toDoc(c.Tree), c.Config)
		var got []string
		for _, s := range p.Segs {
			got = append(got, sig(s))
		}
		if len(got) == 0 {
			got = nil
		}
		if !reflect.DeepEqual(got, c.sig) {
			fail("%s/%s:\n  want %q\n  got  %q", file, c.Name, c.sig, got)
		}
		c.Expect.Segments = p.Segs
		if c.Expect.Segments == nil {
			c.Expect.Segments = []reading.Seg{}
		}
		c.Expect.Tokens = p.Tokens
		// property: chunk 1 sums, ORP within token, anchors round-trip
		for j, s := range p.Segs {
			if s.Seg == "token" && s.Kind != "marker" {
				if n := len(reading.Graphemes(s.Text)); s.ORP < 0 || s.ORP >= n {
					fail("%s/%s: orp %d outside %q", file, c.Name, s.ORP, s.Text)
				}
				_, at := reading.Resolve(p, reading.AnchorFor(p, j))
				for at < len(p.Segs) && !(p.Segs[at].Seg == "token" && p.Segs[at].Kind != "marker") {
					at++
				}
				if at != j {
					fail("%s/%s: anchor of %d resolves to %d", file, c.Name, j, at)
				}
			}
		}
	}
	write(file, m{"reading": 1, "suite": strings.TrimSuffix(file, ".cases.json"), "title": title, "cases": cs})
}

func words(n int, w string) string {
	return strings.TrimSpace(strings.Repeat(w+" ", n))
}

func main() {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("%v", err)
	}
	def := cfg(nil)
	pt := cfg(func(c *cfgT) { c.Lang = "pt-BR" })

	tokens := []planCase{
		plan("plain-sentence", "words, a clause mark and a sentence end", def,
			D(PT("Olá mundo, isto é um teste.")),
			"Olá|word|none", "mundo,|word|clause", "isto|word|none", "é|word|none", "um|word|none", "teste.|word|paragraph"),
		plan("sentence-inside-paragraph", "a sentence end that is not the block end stays sentence", def,
			D(PT("Fim. Começo")),
			"Fim.|word|sentence", "Começo|word|paragraph"),
		plan("attached-quotes", "quotes and brackets stay on the word; closing ones are ignored by the pause class", def,
			D(PT("Ele disse: \"fim.\" (talvez) sim")),
			"Ele|word|none", "disse:|word|clause", "\"fim.\"|word|sentence", "(talvez)|word|none", "sim|word|paragraph"),
		plan("marks", "? ! … are sentence marks; ; : – — are clause marks", def,
			D(PT("a? b! c… d; e: f– g— h")),
			"a?|word|sentence", "b!|word|sentence", "c…|word|sentence", "d;|word|clause", "e:|word|clause", "f–|word|clause", "g—|word|clause", "h|word|paragraph"),
		plan("standalone-dash", "a dash between spaces is a punct token with the clause class", def,
			D(PT("a — b")),
			"a|word|none", "—|punct|clause", "b|word|paragraph"),
		plan("hyphen-short", "a hyphenated word of up to 14 graphemes stays whole", def,
			D(PT("mother-in-law")),
			"mother-in-law|word|paragraph"),
		plan("hyphen-long", "over 14 graphemes the word splits after each hyphen", def,
			D(PT("anti-inconstitucionalissimamente-sim")),
			"anti-|word|none", "inconstitucionalissimamente-|word|none", "sim|word|paragraph"),
		plan("formatting-merges", "inline formatting never splits a word", def,
			D(P(T("un"), Strong(T("believ")), Em(T("a")), Mark(T("ble")), T(" ok"))),
			"unbelievable|word|none", "ok|word|paragraph"),
		plan("link-and-wikilink", "links read their display text and keep the target", def,
			D(P(T("ver "), Link("https://x.org", T("o site")), T(" e "), Wiki("Nota", "", ""), T(" ou "), Wiki("Outra", "apelido", ""))),
			"ver|word|none", "o|word|none", "site|word|none", "e|word|none", "Nota|word|none", "ou|word|none", "apelido|word|paragraph"),
		plan("tag-kbd-img-fnref", "tag reads without #, kbd and img alt read as text, fnref is skipped", def,
			D(P(T("a "), Tag("lumi"), T(" "), Kbd("Ctrl"), T(" "), Img("foto"), FnRef(), T(" fim"))),
			"a|word|none", "lumi|word|none", "Ctrl|word|none", "foto|word|none", "fim|word|paragraph"),
		plan("codespan-whole", "an inline code span is one token with the code kind, its spaces kept", def,
			D(P(T("use "), CodeSpan("a b c"), T(", sim"))),
			"use|word|none", "a b c,|code|clause", "sim|word|paragraph"),
		plan("math-attached", "inline math is one math token", def,
			D(P(T("vale "), Math("x^2"), T(".")), P(T("ok"))),
			"vale|word|none", "x^2.|math|paragraph", "ok|word|paragraph"),
		plan("numbers", "digits with separators are numbers; a final dot is still a sentence mark", def,
			D(PT("são 3.14 e 10% ou $5,00 em R$7 x2.")),
			"são|word|none", "3.14|number|none", "e|word|none", "10%|number|none", "ou|word|none", "$5,00|number|none", "em|word|none", "R$7|word|none", "x2.|word|paragraph"),
		plan("abbrev-pt", "pt abbreviations and single capitals do not end a sentence", pt,
			D(PT("O Dr. Silva e A. B. Costa chegaram, p.ex. ontem etc. Fim.")),
			"O|word|none", "Dr.|word|none", "Silva|word|none", "e|word|none", "A.|word|none", "B.|word|none", "Costa|word|none", "chegaram,|word|clause", "p.ex.|word|none", "ontem|word|none", "etc.|word|none", "Fim.|word|paragraph"),
		plan("abbrev-en-vs-pt", "p.ex. is an abbreviation only in the pt list", def,
			D(PT("p.ex. sim")),
			"p.ex.|word|sentence", "sim|word|paragraph"),
		plan("abbrev-en", "en abbreviations", cfg(func(c *cfgT) { c.Lang = "en" }),
			D(PT("Mr. Smith, e.g. Dr. Who vs. Prof. X.")),
			"Mr.|word|none", "Smith,|word|clause", "e.g.|word|none", "Dr.|word|none", "Who|word|none", "vs.|word|none", "Prof.|word|none", "X.|word|paragraph"),
		plan("hard-break", "a br ends the token before it with a soft pause", def,
			D(P(T("a"), Br(), T("b c"))),
			"a|word|soft", "b|word|none", "c|word|paragraph"),
		plan("utf16-offsets", "offsets are UTF-16: an emoji counts two units", def,
			D(PT("😀 ok é")),
			"😀|punct|none", "ok|word|none", "é|word|paragraph"),
		plan("no-break-space", "NBSP does not split", def,
			D(PT("10\u00a0km ok")),
			"10\u00a0km|word|none", "ok|word|paragraph"),
		plan("cjk-per-grapheme", "CJK splits per grapheme and keeps closing punctuation on the grapheme", def,
			D(PT("日本語です。 ok")),
			"日|word|none", "本|word|none", "語|word|none", "で|word|none", "す。|word|sentence", "ok|word|paragraph"),
		plan("cjk-opening-bracket", "an opening bracket attaches to the next grapheme", def,
			D(PT("「日本」、")),
			"「日|word|none", "本」、|word|paragraph"),
		plan("cjk-mixed-latin", "latin runs inside a CJK word stay together", def,
			D(PT("日本ABC語")),
			"日|word|none", "本|word|none", "ABC|word|none", "語|word|paragraph"),
		plan("empty-and-blank", "blocks without text yield nothing", def,
			D(PT("   "), P(T("")), PT("x")),
			"x|word|paragraph"),
		plan("empty-doc", "no blocks", def, D()),
		plan("paragraph-ends", "the last token of a paragraph takes the paragraph class even after a sentence mark", def,
			D(PT("Um fim."), PT("Outro")),
			"Um|word|none", "fim.|word|paragraph", "Outro|word|paragraph"),
	}
	runPlans("tokens.cases.json", "Tokenizer: splitting, attached punctuation, kinds, pause classes, offsets", tokens)

	scale := func(s float64) cfgT { return cfg(func(c *cfgT) { c.PauseScale = s }) }
	blocks := []planCase{
		plan("heading-1", "levels 1 and 2: hold 700 before, 400 after", def,
			D(H(1, T("Título")), PT("x")),
			"hold:700:before", "Título|word|none", "hold:400:after", "x|word|paragraph"),
		plan("heading-4", "levels 3 to 6: hold 400 before, 200 after", def,
			D(H(4, T("Seção um"))),
			"hold:400:before", "Seção|word|none", "um|word|none", "hold:200:after"),
		plan("heading-scale-0", "pause-scale 0 drops every hold", scale(0),
			D(H(2, T("A")), PT("b")),
			"A|word|none", "b|word|paragraph"),
		plan("heading-scale-half", "holds scale with pause-scale", scale(0.5),
			D(H(1, T("A"))),
			"hold:350:before", "A|word|none", "hold:200:after"),
		plan("heading-scale-2", "pause-scale 2 doubles holds", scale(2),
			D(H(3, T("A"))),
			"hold:800:before", "A|word|none", "hold:400:after"),
		plan("code-unit", "a code block is one unit with its language and line count", def,
			D(CodeB("js", "a();\nb();\nc();\n"), PT("x")),
			"unit:code:600", "x|word|paragraph"),
		plan("code-unit-no-lang", "no language", def, D(CodeB("", "x")), "unit:code:600"),
		plan("code-skip", "code skip emits nothing", cfg(func(c *cfgT) { c.Code = "skip" }),
			D(CodeB("js", "a"), PT("x")),
			"x|word|paragraph"),
		plan("code-read", "code read: hold 600 before, tokens of kind code, soft pause at line ends, no punctuation classes", cfg(func(c *cfgT) { c.Code = "read" }),
			D(CodeB("go", "a := f(x);\nb, c")),
			"hold:600:before", "a|code|none", ":=|code|none", "f(x);|code|soft", "b,|code|none", "c|code|paragraph"),
		plan("math-block", "a math code block is always a unit", cfg(func(c *cfgT) { c.Code = "skip" }),
			D(CodeB("math", "E=mc^2")),
			"unit:math:600"),
		plan("table-unit", "a table is one unit with rows (head included) and columns", def,
			D(Table([]string{"a", "b"}, []string{"1", "2"}, []string{"3", "4"}), PT("x")),
			"unit:table:600", "x|word|paragraph"),
		plan("table-skip", "table skip emits nothing", cfg(func(c *cfgT) { c.Table = "skip" }),
			D(Table([]string{"a"}, []string{"1"}))),
		plan("table-read", "table read: hold, cells in order, soft pause at the end of each row", cfg(func(c *cfgT) { c.Table = "read" }),
			D(Table([]string{"nome", "qtd"}, []string{"maçã", "3"}, []string{"pera", "10"})),
			"hold:600:before", "nome|word|none", "qtd|word|soft", "maçã|word|none", "3|number|soft", "pera|word|none", "10|number|paragraph"),
		plan("embed-image", "an image is a unit; its alt text travels with it", def,
			D(EmbedImg("image", "um gato")),
			"unit:image:600"),
		plan("embed-kinds", "video, youtube, audio and pdf are units", def,
			D(EmbedImg("video", ""), m{"t": "embed", "kind": "youtube", "id": "abc"}, EmbedImg("audio", "som"), EmbedImg("pdf", "")),
			"unit:video:600", "unit:video:600", "unit:audio:600", "unit:pdf:600"),
		plan("embed-note-expanded", "an expanded note embed is read inline", def,
			D(PT("antes"), EmbedNote("Outra", PT("dentro")), PT("depois")),
			"antes|word|paragraph", "dentro|word|paragraph", "depois|word|paragraph"),
		plan("embed-note-unexpanded", "an unexpanded embed (cycle, unresolved) is skipped", def,
			D(PT("antes"), EmbedNote("Outra")),
			"antes|word|paragraph"),
		plan("callout-open", "title first, hold 300 after it, then the body", def,
			D(Callout("none", "Aviso", PT("corpo aqui"))),
			"Aviso|word|none", "hold:300:after", "corpo|word|none", "aqui|word|paragraph"),
		plan("callout-folded", "a folded callout reads only its title", def,
			D(Callout("closed", "Aviso", PT("corpo"))),
			"Aviso|word|none", "hold:300:after"),
		plan("callout-foldable-open", "an open foldable callout reads its body", def,
			D(Callout("open", "T", PT("c"))),
			"T|word|none", "hold:300:after", "c|word|paragraph"),
		plan("skipped-blocks", "hr and html are skipped", def,
			D(Hr(), Html(), PT("a"), Hr()),
			"a|word|paragraph"),
		plan("footnotes-off", "footnotes are skipped by default", def,
			D(P(T("a"), FnRef()), Footnotes("nota")),
			"a|word|paragraph"),
		plan("footnotes-on", "footnotes read last with a numbered marker when enabled", cfg(func(c *cfgT) { c.Footnotes = true }),
			D(P(T("a"), FnRef()), Footnotes("nota")),
			"a|word|paragraph", "marker:1.", "nota|word|paragraph"),
		plan("list-unordered-tight", "markers are tokens of kind marker; a tight item ends with a soft pause", def,
			D(List(false, true, Item(PT("um")), Item(PT("dois")))),
			"marker:•", "um|word|soft", "marker:•", "dois|word|soft"),
		plan("list-ordered-loose", "a loose item ends with the paragraph class", def,
			D(List(true, false, Item(PT("um")), Item(PT("dois")))),
			"marker:1.", "um|word|paragraph", "marker:2.", "dois|word|paragraph"),
		plan("list-tasks-nested", "task markers and a nested list inside an item", def,
			D(List(false, true, Task(true, PT("feito"), List(false, true, Item(PT("filho")))), Task(false, PT("falta")))),
			"marker:☑", "feito|word|soft", "marker:•", "filho|word|soft", "marker:☐", "falta|word|soft"),
		plan("quote-nested", "quote paragraphs end with the paragraph class", def,
			D(Quote(PT("a"), Quote(PT("b")))),
			"a|word|paragraph", "b|word|paragraph"),
		plan("scale-0-keeps-units", "pause-scale 0 gives units 0 ms", scale(0),
			D(CodeB("js", "a"), EmbedImg("image", "x")),
			"unit:code:0", "unit:image:0"),
	}
	runPlans("blocks.cases.json", "Block rules: holds, units, code, tables, embeds, callouts, lists", blocks)

	orpCases()
	delayCases()
	etaCases()
	resumeCases()
	if failed {
		fmt.Fprintln(os.Stderr, "genreading: hand-written expectations disagree with the reference; nothing more written")
		os.Exit(1)
	}
	flush()
}
