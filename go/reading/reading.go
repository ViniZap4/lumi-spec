// Package reading is the reference model of lumi-reading/1 (docs/SPEC-LEITURA.md §3):
// a pure tokenizer and timer over the LFM render tree. No clock, no DOM, no
// locale lookups. The same input gives the same output in Go, TS and Swift;
// vectors/reading holds the shared cases.
package reading

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ---- input: the render tree (the subset the model reads) ----

// Node is a render-tree node (docs/SPEC-LFM.md §5). For `embed` of kind
// `note`, C holds the transcluded blocks when the client expanded it.
type Node struct {
	T       string          `json:"t"`
	V       string          `json:"v,omitempty"`
	C       []Node          `json:"c,omitempty"`
	Level   int             `json:"level,omitempty"`
	Lang    string          `json:"lang,omitempty"`
	Text    string          `json:"text,omitempty"`
	Kind    string          `json:"kind,omitempty"`
	Fold    string          `json:"fold,omitempty"`
	Title   []Node          `json:"title,omitempty"`
	Ordered bool            `json:"ordered,omitempty"`
	Tight   bool            `json:"tight,omitempty"`
	Start   *int            `json:"start,omitempty"`
	Items   json.RawMessage `json:"items,omitempty"`
	Checked *bool           `json:"checked,omitempty"`
	Head    [][]Node        `json:"head,omitempty"`
	Rows    [][][]Node      `json:"rows,omitempty"`
	Href    string          `json:"href,omitempty"`
	Target  string          `json:"target,omitempty"`
	Heading string          `json:"heading,omitempty"`
	Alias   string          `json:"alias,omitempty"`
	Embed   bool            `json:"embed,omitempty"`
	Alt     string          `json:"alt,omitempty"`
}

// Doc is the render tree root.
type Doc struct {
	T           string  `json:"t"`
	Frontmatter *string `json:"frontmatter"`
	C           []Node  `json:"c"`
}

// Config is the user-tunable part (§3.3, §3.4, §4). Everything else is a constant.
type Config struct {
	WPM        int     `json:"wpm"`
	Chunk      int     `json:"chunk"`
	PauseScale float64 `json:"pause_scale"`
	Ramp       bool    `json:"ramp"`
	RampMax    int     `json:"ramp_max"` // 0 = wpm * 1.5
	Code       string  `json:"code"`     // skip | unit | read
	Table      string  `json:"table"`    // skip | unit | read
	Footnotes  bool    `json:"footnotes"`
	Lang       string  `json:"lang"` // "pt*" picks the pt abbreviations, anything else the en ones
}

// DefaultConfig is the default of every setting.
func DefaultConfig() Config {
	return Config{WPM: 250, Chunk: 1, PauseScale: 1, Code: "unit", Table: "unit"}
}

func (c Config) norm() Config {
	c.WPM = clampInt(c.WPM, 60, 900)
	c.Chunk = clampInt(c.Chunk, 1, 4)
	c.PauseScale = math.Max(0, math.Min(2, c.PauseScale))
	if c.Code == "" {
		c.Code = "unit"
	}
	if c.Table == "" {
		c.Table = "unit"
	}
	return c
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---- output ----

// Link is the target a token carries so Enter can follow it (§4).
type Link struct {
	Href    string `json:"href,omitempty"`
	Wiki    string `json:"wiki,omitempty"`
	Heading string `json:"heading,omitempty"`
}

// Seg is one plan segment: a token, a hold or a unit.
type Seg struct {
	Seg   string // token | hold | unit
	Text  string
	Start int
	End   int
	Kind  string // word number punct code math marker
	Pause string // none clause sentence soft paragraph
	Path  []int
	Hash  string
	ORP   int
	Delay int
	Link  *Link
	MS    int    // hold, unit
	At    string // hold: before | after
	Unit  string // code table math image video audio pdf
	Lang  string // unit code
	Lines int    // unit code
	Rows  int    // unit table
	Cols  int    // unit table
	Alt   string // unit image video audio pdf
}

// MarshalJSON writes only the fields of the segment's type.
func (s Seg) MarshalJSON() ([]byte, error) {
	m := map[string]any{"seg": s.Seg, "path": s.Path, "hash": s.Hash}
	switch s.Seg {
	case "token":
		m["text"], m["start"], m["end"], m["kind"], m["pause"], m["orp"], m["delay"] = s.Text, s.Start, s.End, s.Kind, s.Pause, s.ORP, s.Delay
		if s.Link != nil {
			m["link"] = s.Link
		}
	case "hold":
		m["ms"], m["at"] = s.MS, s.At
	case "unit":
		m["unit"], m["ms"] = s.Unit, s.MS
		switch s.Unit {
		case "code":
			m["lang"], m["lines"] = s.Lang, s.Lines
		case "table":
			m["rows"], m["cols"] = s.Rows, s.Cols
		case "image", "video", "audio", "pdf":
			m["alt"] = s.Alt
		}
	}
	return json.Marshal(m)
}

// Block is a reading block that produced segments: [First, End) in Plan.Segs.
type Block struct {
	Path  []int  `json:"path"`
	Hash  string `json:"hash"`
	Len   int    `json:"len"` // UTF-16 length of the block's plain text
	First int    `json:"first"`
	End   int    `json:"end"`
}

// Plan is the ordered segment list of one note.
type Plan struct {
	Segs   []Seg
	Blocks []Block
	Tokens int // reading tokens (markers excluded)
}

// ---- constants (§3) ----

var pauseP = map[string]float64{"none": 1.0, "clause": 1.5, "sentence": 2.2, "soft": 2.4, "paragraph": 3.0}
var pauseRank = map[string]int{"none": 0, "clause": 1, "sentence": 2, "soft": 3, "paragraph": 4}
var chunkScale = [5]float64{0, 1, 0.85, 0.7225, 0.614125}

const (
	holdUnit   = 600 // code, table, math, image entry
	holdTitle  = 300 // callout title, after
	rampTokens = 120
	maxWPM     = 900
)

func maxPause(a, b string) string {
	if pauseRank[b] > pauseRank[a] {
		return b
	}
	return a
}

const leadSet = "\"'([{¿¡«“‘„‹•◦▪「『（【《〈"
const closeSet = "\"')]}»”’›」』）】》〉"
const clauseSet = ",;:–—，、；："
const sentenceSet = ".!?…。！？"

var abbrEN = map[string]bool{"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true, "sr": true, "jr": true, "st": true, "vs": true, "etc": true, "e.g": true, "i.e": true, "cf": true, "fig": true, "no": true}
var abbrPT = map[string]bool{"sr": true, "sra": true, "srs": true, "srta": true, "dr": true, "dra": true, "prof": true, "profa": true, "etc": true, "p.ex": true, "ex": true, "av": true, "pág": true, "págs": true, "cap": true, "fig": true, "tel": true, "apt": true, "ltda": true, "nº": true}

// ---- graphemes (rule G, simplified UAX 29; §3.1) ----

// Graphemes splits s into grapheme clusters: a CR LF pair, a regional-indicator
// pair, or a base rune followed by combining marks (Mn, Mc, Me), ZWNJ, emoji
// modifiers U+1F3FB..1F3FF, tag characters, and ZWJ with the rune it joins.
func Graphemes(s string) []string {
	rs := []rune(s)
	var out []string
	for i := 0; i < len(rs); {
		j := i + 1
		switch {
		case rs[i] == '\r' && j < len(rs) && rs[j] == '\n':
			j++
		case isRI(rs[i]) && j < len(rs) && isRI(rs[j]):
			j++
		case rs[i] != '\n' && rs[i] != '\r':
			for j < len(rs) {
				r := rs[j]
				if r == 0x200D && j+1 < len(rs) {
					j += 2
					continue
				}
				if extend(r) {
					j++
					continue
				}
				break
			}
		}
		out = append(out, string(rs[i:j]))
		i = j
	}
	return out
}

func isRI(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

func extend(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me) || r == 0x200C || r == 0x200D ||
		(r >= 0x1F3FB && r <= 0x1F3FF) || (r >= 0xE0020 && r <= 0xE007F)
}

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai)
}

func gclass(g string) int { // 1 CJK, 2 punctuation or symbol, 3 other
	r, _ := utf8.DecodeRuneInString(g)
	switch {
	case isCJK(r):
		return 1
	case unicode.IsPunct(r) || unicode.IsSymbol(r):
		return 2
	}
	return 3
}

func isSpace(r rune) bool {
	return unicode.IsSpace(r) && r != 0xA0 && r != 0x2007 && r != 0x202F
}

func u16len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// Hash is the 32-bit FNV-1a hash of s's UTF-8 bytes as 8 lower-case hex digits (§3.7).
func Hash(s string) string {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return fmt.Sprintf("%08x", h)
}

// ---- ORP (§3.2) ----

func stripLead(gs []string) int {
	n := 0
	for n < len(gs) && strings.Contains(leadSet, gs[n]) {
		n++
	}
	if n == len(gs) {
		return 0
	}
	return n
}

// ORP is the 0-based grapheme index of the optimal recognition point of text.
func ORP(text string) int {
	gs := Graphemes(text)
	lead := stripLead(gs)
	return lead + orpTable(len(gs)-lead)
}

func orpTable(n int) int {
	switch {
	case n <= 1:
		return 0
	case n <= 5:
		return 1
	case n <= 9:
		return 2
	case n <= 13:
		return 3
	}
	return 4
}

// ---- delay (§3.3, §3.4) ----

func round(x float64) int { return int(math.Floor(x + 0.5)) }

// TokenDelay is the delay in ms of one token at wpm (already ramped).
func TokenDelay(text, kind, pause string, wpm float64, pauseScale float64) int {
	if kind == "marker" {
		return 0
	}
	gs := Graphemes(text)
	n := len(gs) - stripLead(gs)
	l := 1.0
	switch kind {
	case "number":
		l = 1.3
	case "code", "math":
		l = 1.8
	default:
		l = math.Min(1.6, 1+0.04*float64(maxInt(0, n-6)))
	}
	ps := 1 + (pauseP[pause]-1)*pauseScale
	return round(60000 / wpm * l * ps)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// HoldMS is a fixed hold scaled by pause-scale.
func HoldMS(ms int, pauseScale float64) int { return round(float64(ms) * pauseScale) }

// EffectiveWPM is the ramped wpm of the token at position i since the last resume.
func EffectiveWPM(c Config, i int) float64 {
	c = c.norm()
	w0 := float64(c.WPM)
	if !c.Ramp {
		return w0
	}
	mx := math.Min(maxWPM, w0*1.5)
	if c.RampMax > 0 {
		mx = math.Min(maxWPM, float64(c.RampMax))
	}
	mx = math.Max(mx, w0)
	return w0 + (mx-w0)*math.Min(1, float64(i)/rampTokens)
}

// ---- tokenizer ----

type cell struct {
	r       rune
	atom    byte // 0 none, 'c' code, 'm' math
	nosplit bool // whitespace inside does not split (inline atoms)
	link    int  // index+1 into builder.links
}

type builder struct {
	cfg    Config
	abbr   map[string]bool
	segs   []Seg
	blocks []Block
	links  []Link
	tokens int
}

// Build walks the tree and returns the plan.
func Build(doc Doc, cfg Config) *Plan {
	cfg = cfg.norm()
	b := &builder{cfg: cfg, abbr: abbrEN}
	if strings.HasPrefix(strings.ToLower(cfg.Lang), "pt") {
		b.abbr = abbrPT
	}
	b.blocksOf(doc.C, nil, "paragraph")
	return &Plan{Segs: b.segs, Blocks: b.blocks, Tokens: b.tokens}
}

func cp(path []int, i int) []int {
	out := make([]int, len(path)+1)
	copy(out, path)
	out[len(path)] = i
	return out
}

func (b *builder) blocksOf(nodes []Node, path []int, end string) {
	for i, n := range nodes {
		p := cp(path, i)
		switch n.T {
		case "para":
			b.textBlock(b.inlines(n.C, nil), p, end, nil)
		case "heading":
			before, after := 700, 400
			if n.Level >= 3 {
				before, after = 400, 200
			}
			b.textBlock(b.inlines(n.C, nil), p, "none", &holds{before, after})
		case "code":
			b.code(n, p)
		case "quote":
			b.blocksOf(n.C, p, "paragraph")
		case "callout":
			b.textBlock(b.inlines(n.Title, nil), cp(p, -1), "none", &holds{0, holdTitle})
			if n.Fold != "closed" {
				b.blocksOf(n.C, p, "paragraph")
			}
		case "list":
			b.list(n, p)
		case "table":
			b.table(n, p)
		case "embed":
			b.embed(n, p)
		case "footnotes":
			if b.cfg.Footnotes {
				var items []struct {
					N int    `json:"n"`
					C []Node `json:"c"`
				}
				_ = json.Unmarshal(n.Items, &items)
				for j, it := range items {
					ip := cp(p, j)
					b.marker(fmt.Sprintf("%d.", it.N), ip)
					b.textBlock(b.inlines(it.C, nil), ip, "paragraph", nil)
				}
			}
		}
	}
}

func (b *builder) marker(text string, path []int) {
	b.segs = append(b.segs, Seg{Seg: "token", Text: text, Kind: "marker", Pause: "none", Path: path, Hash: Hash("")})
}

func (b *builder) list(n Node, p []int) {
	var items []Node
	_ = json.Unmarshal(n.Items, &items)
	start := 1
	if n.Start != nil {
		start = *n.Start
	}
	end := "paragraph"
	if n.Tight {
		end = "soft"
	}
	for j, it := range items {
		ip := cp(p, j)
		m := "•"
		switch {
		case it.Checked != nil && *it.Checked:
			m = "☑"
		case it.Checked != nil:
			m = "☐"
		case n.Ordered:
			m = fmt.Sprintf("%d.", start+j)
		}
		b.marker(m, ip)
		b.blocksOf(it.C, ip, end)
	}
}

func (b *builder) embed(n Node, p []int) {
	unit := ""
	switch n.Kind {
	case "note":
		b.blocksOf(n.C, p, "paragraph")
		return
	case "image", "audio", "pdf":
		unit = n.Kind
	case "video", "youtube", "vimeo":
		unit = "video"
	default:
		return
	}
	b.addUnit(Seg{Unit: unit, Alt: n.Alt}, p, n.Alt)
}

func (b *builder) addUnit(s Seg, p []int, plain string) {
	s.Seg, s.Path, s.Hash = "unit", p, Hash(plain)
	s.MS = HoldMS(holdUnit, b.cfg.PauseScale)
	b.blocks = append(b.blocks, Block{Path: p, Hash: s.Hash, Len: u16len(plain), First: len(b.segs), End: len(b.segs) + 1})
	b.segs = append(b.segs, s)
}

func (b *builder) code(n Node, p []int) {
	if n.Lang == "math" {
		b.addUnit(Seg{Unit: "math"}, p, n.Text)
		return
	}
	switch b.cfg.Code {
	case "unit":
		lines := strings.Split(strings.TrimSuffix(n.Text, "\n"), "\n")
		cnt := len(lines)
		if n.Text == "" {
			cnt = 0
		}
		b.addUnit(Seg{Unit: "code", Lang: n.Lang, Lines: cnt}, p, n.Text)
	case "read":
		var cs []cell
		for _, r := range n.Text {
			cs = append(cs, cell{r: r, atom: 'c'})
		}
		b.textBlock(cs, p, "paragraph", &holds{holdUnit, 0})
	}
}

func (b *builder) table(n Node, p []int) {
	plain := func() []cell {
		var cs []cell
		row := func(cells [][]Node) {
			for k, c := range cells {
				if k > 0 {
					cs = append(cs, cell{r: '\t'})
				}
				cs = append(cs, b.inlines(c, nil)...)
			}
		}
		row(n.Head)
		for _, r := range n.Rows {
			cs = append(cs, cell{r: '\n'})
			row(r)
		}
		return cs
	}
	switch b.cfg.Table {
	case "unit":
		cs := plain()
		var sb strings.Builder
		for _, c := range cs {
			sb.WriteRune(c.r)
		}
		b.addUnit(Seg{Unit: "table", Rows: len(n.Rows) + 1, Cols: len(n.Head)}, p, sb.String())
	case "read":
		b.textBlock(plain(), p, "paragraph", &holds{holdUnit, 0})
	}
}

// inlines flattens inline nodes to cells (display text, §3.1).
func (b *builder) inlines(nodes []Node, link []int) []cell {
	var out []cell
	add := func(s string, atom byte, nosplit bool) {
		l := 0
		if len(link) > 0 {
			l = link[0]
		}
		for _, r := range s {
			out = append(out, cell{r: r, atom: atom, nosplit: nosplit, link: l})
		}
	}
	for _, n := range nodes {
		switch n.T {
		case "text", "kbd", "tag":
			add(n.V, 0, false)
		case "br":
			add("\n", 0, false)
		case "em", "strong", "del", "mark":
			out = append(out, b.inlines(n.C, link)...)
		case "codespan":
			add(n.V, 'c', true)
		case "math":
			add(n.V, 'm', true)
		case "img":
			add(n.Alt, 0, false)
		case "link":
			b.links = append(b.links, Link{Href: n.Href})
			out = append(out, b.inlines(n.C, []int{len(b.links)})...)
		case "wikilink":
			if n.Embed {
				continue
			}
			disp := n.Alias
			if disp == "" {
				disp = n.Target
			}
			if disp == "" {
				disp = n.Heading
			}
			b.links = append(b.links, Link{Wiki: n.Target, Heading: n.Heading})
			saved := link
			link = []int{len(b.links)}
			add(disp, 0, false)
			link = saved
		}
	}
	return out
}

type holds struct{ before, after int }

func (b *builder) textBlock(cs []cell, path []int, end string, h *holds) {
	var sb strings.Builder
	for _, c := range cs {
		sb.WriteRune(c.r)
	}
	plain := sb.String()
	hash := Hash(plain)
	first := len(b.segs)
	toks := b.tokenize(cs, path, hash, end)
	if len(toks) == 0 {
		return
	}
	hold := func(ms int, at string) {
		if ms = HoldMS(ms, b.cfg.PauseScale); ms > 0 {
			b.segs = append(b.segs, Seg{Seg: "hold", MS: ms, At: at, Path: path, Hash: hash})
		}
	}
	if h != nil {
		hold(h.before, "before")
	}
	b.segs = append(b.segs, toks...)
	if h != nil {
		hold(h.after, "after")
	}
	b.tokens += len(toks)
	b.blocks = append(b.blocks, Block{Path: path, Hash: hash, Len: u16len(plain), First: first, End: len(b.segs)})
}

func (b *builder) tokenize(cs []cell, path []int, hash, end string) []Seg {
	off := make([]int, len(cs)+1)
	for i, c := range cs {
		off[i+1] = off[i] + 1
		if c.r >= 0x10000 {
			off[i+1]++
		}
	}
	var words [][2]int
	for i := 0; i < len(cs); {
		if isSpace(cs[i].r) && !cs[i].nosplit {
			i++
			continue
		}
		s := i
		for i < len(cs) && !(isSpace(cs[i].r) && !cs[i].nosplit) {
			i++
		}
		words = append(words, [2]int{s, i})
	}
	var out []Seg
	for wi, w := range words {
		nextStart := len(cs)
		if wi+1 < len(words) {
			nextStart = words[wi+1][0]
		}
		nl := false
		for k := w[1]; k < nextStart; k++ {
			if cs[k].r == '\n' {
				nl = true
			}
		}
		pieces := b.split(cs, w[0], w[1])
		for pi, pc := range pieces {
			var sb strings.Builder
			for _, c := range cs[pc[0]:pc[1]] {
				sb.WriteRune(c.r)
			}
			t := Seg{Seg: "token", Text: sb.String(), Start: off[pc[0]], End: off[pc[1]], Path: path, Hash: hash}
			t.Kind = kindOf(t.Text, cs[pc[0]:pc[1]])
			t.Pause = "none"
			if cs[pc[1]-1].atom == 0 {
				t.Pause = b.punctClass(t.Text)
			}
			if pi == len(pieces)-1 && nl {
				t.Pause = maxPause(t.Pause, "soft")
			}
			for _, c := range cs[pc[0]:pc[1]] {
				if c.link > 0 {
					l := b.links[c.link-1]
					t.Link = &l
					break
				}
			}
			out = append(out, t)
		}
	}
	if len(out) > 0 {
		last := &out[len(out)-1]
		last.Pause = maxPause(last.Pause, end)
	}
	for i := range out {
		out[i].ORP = ORP(out[i].Text)
		out[i].Delay = TokenDelay(out[i].Text, out[i].Kind, out[i].Pause, float64(b.cfg.WPM), b.cfg.PauseScale)
	}
	return out
}

// split cuts one whitespace-delimited word [s,e) into tokens (§3.1): per
// grapheme for CJK/Thai, after a hyphen when longer than 14 graphemes, else whole.
func (b *builder) split(cs []cell, s, e int) [][2]int {
	// graphemes as rune ranges
	type g struct{ a, b int }
	var word strings.Builder
	for _, c := range cs[s:e] {
		word.WriteRune(c.r)
	}
	var gs []g
	i := s
	for _, gr := range Graphemes(word.String()) {
		n := len([]rune(gr))
		gs = append(gs, g{i, i + n})
		i += n
	}
	atom := false
	cjk := false
	for _, c := range cs[s:e] {
		if c.atom != 0 {
			atom = true
		}
		if isCJK(c.r) {
			cjk = true
		}
	}
	if atom {
		return [][2]int{{s, e}}
	}
	if cjk {
		var out [][2]int
		cur := [2]int{-1, -1}
		hasCJK, hasOther := false, false
		flush := func() {
			if cur[0] >= 0 {
				out = append(out, cur)
			}
			cur = [2]int{-1, -1}
			hasCJK, hasOther = false, false
		}
		for _, x := range gs {
			var sb strings.Builder
			for _, c := range cs[x.a:x.b] {
				sb.WriteRune(c.r)
			}
			gr := sb.String()
			switch gclass(gr) {
			case 1:
				if hasCJK || hasOther {
					flush()
				}
				hasCJK = true
			case 3:
				if hasCJK {
					flush()
				}
				hasOther = true
			case 2:
				if (hasCJK || hasOther) && strings.Contains(leadSet, gr) {
					flush()
				}
			}
			if cur[0] < 0 {
				cur[0] = x.a
			}
			cur[1] = x.b
		}
		flush()
		return out
	}
	if len(gs) > 14 {
		var out [][2]int
		st := s
		for k, x := range gs {
			if cs[x.a].r == '-' && x.b-x.a == 1 && k < len(gs)-1 {
				out = append(out, [2]int{st, x.b})
				st = x.b
			}
		}
		out = append(out, [2]int{st, e})
		return out
	}
	return [][2]int{{s, e}}
}

func kindOf(text string, cs []cell) string {
	for _, c := range cs {
		if c.atom == 'm' {
			return "math"
		}
	}
	for _, c := range cs {
		if c.atom == 'c' {
			return "code"
		}
	}
	rs := []rune(text)
	a, z := 0, len(rs)
	isP := func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }
	for a < z && isP(rs[a]) {
		a++
	}
	for z > a && isP(rs[z-1]) {
		z--
	}
	if a == z {
		return "punct"
	}
	digit := false
	for _, r := range rs[a:z] {
		switch {
		case unicode.IsDigit(r):
			digit = true
		case strings.ContainsRune(".,:/%-+", r):
		default:
			return "word"
		}
	}
	if digit {
		return "number"
	}
	return "word"
}

// punctClass is the pause class of the last grapheme of text, ignoring closing
// quotes and brackets (§3.3), with abbreviations downgraded.
func (b *builder) punctClass(text string) string {
	gs := Graphemes(text)
	k := len(gs)
	for k > 0 && strings.Contains(closeSet, gs[k-1]) {
		k--
	}
	if k == 0 {
		return "none"
	}
	m := gs[k-1]
	switch {
	case strings.Contains(clauseSet, m):
		return "clause"
	case strings.Contains(sentenceSet, m):
		if m == "." && b.isAbbr(gs[:k-1]) {
			return "none"
		}
		return "sentence"
	}
	return "none"
}

func (b *builder) isAbbr(gs []string) bool {
	a := stripLead(gs)
	core := gs[a:]
	if len(core) == 0 {
		return false
	}
	if len(core) == 1 {
		r, _ := utf8.DecodeRuneInString(core[0])
		return unicode.IsUpper(r)
	}
	return b.abbr[strings.ToLower(strings.Join(core, ""))]
}

// ---- timeline, progress, time left (§3.2, §3.5) ----

// Step is one timed step: a chunk of tokens, a hold, a unit or a marker.
type Step struct {
	Kind string `json:"kind"` // chunk | hold | unit | marker
	From int    `json:"from"` // first segment
	To   int    `json:"to"`   // one past the last segment
	ORP  int    `json:"orp"`  // chunk: segment index of the token carrying the ORP; else -1
	MS   int    `json:"ms"`
}

func samePath(a, b []int) bool {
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

// Timeline plans the steps from segment `from` on. rampIdx is the number of
// tokens already read since the last resume or seek over 10 s.
func Timeline(p *Plan, cfg Config, from, rampIdx int) []Step {
	cfg = cfg.norm()
	var out []Step
	r := rampIdx
	for i := from; i < len(p.Segs); {
		s := p.Segs[i]
		switch {
		case s.Seg == "hold" || s.Seg == "unit":
			out = append(out, Step{Kind: s.Seg, From: i, To: i + 1, ORP: -1, MS: s.MS})
			i++
		case s.Kind == "marker":
			out = append(out, Step{Kind: "marker", From: i, To: i + 1, ORP: -1})
			i++
		default:
			j, sum, best, bestN := i, 0, i, -1
			for j < len(p.Segs) && j-i < cfg.Chunk {
				t := p.Segs[j]
				if t.Seg != "token" || t.Kind == "marker" || !samePath(t.Path, s.Path) {
					break
				}
				atom := t.Kind == "code" || t.Kind == "math"
				if j > i && (atom || pauseRank[p.Segs[j-1].Pause] >= 1) {
					break
				}
				sum += TokenDelay(t.Text, t.Kind, t.Pause, EffectiveWPM(cfg, r), cfg.PauseScale)
				r++
				if n := len(Graphemes(t.Text)); n > bestN {
					bestN, best = n, j
				}
				j++
				if atom {
					break
				}
			}
			out = append(out, Step{Kind: "chunk", From: i, To: j, ORP: best, MS: round(float64(sum) * chunkScale[j-i])})
			i = j
		}
	}
	return out
}

// Progress is (tokens read before segment seg, total tokens).
func Progress(p *Plan, seg int) (int, int) {
	read := 0
	for i := 0; i < seg && i < len(p.Segs); i++ {
		if p.Segs[i].Seg == "token" && p.Segs[i].Kind != "marker" {
			read++
		}
	}
	return read, p.Tokens
}

// TimeLeft is the sum of the remaining steps in ms, and the shown value in
// seconds: rounded up to 10 s under 10 minutes, to whole minutes above.
func TimeLeft(p *Plan, cfg Config, from, rampIdx int) (ms, shownSeconds int) {
	for _, s := range Timeline(p, cfg, from, rampIdx) {
		ms += s.MS
	}
	step := 10000
	if ms >= 600000 {
		step = 60000
	}
	return ms, (ms + step - 1) / step * step / 1000
}

// ---- resume (§3.7) ----

// Anchor is a position that survives edits.
type Anchor struct {
	Path   []int  `json:"path"`
	Hash   string `json:"hash"`
	Offset int    `json:"offset"`
}

// AnchorFor is the anchor of segment seg.
func AnchorFor(p *Plan, seg int) Anchor {
	s := p.Segs[seg]
	a := Anchor{Path: s.Path, Hash: s.Hash}
	if s.Seg == "token" && s.Kind != "marker" {
		a.Offset = s.Start
	}
	return a
}

func (p *Plan) land(b Block, offset int) int {
	if offset <= 0 {
		return b.First
	}
	for i := b.First; i < b.End; i++ {
		if p.Segs[i].Seg == "token" && p.Segs[i].Start >= offset {
			return i
		}
	}
	return b.End
}

func pathLess(a, b []int) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return len(a) < len(b)
}

// Resolve maps an anchor to a segment index of p and says which of the five
// steps of §3.7 matched.
func Resolve(p *Plan, a Anchor) (step, seg int) {
	for _, b := range p.Blocks {
		if samePath(b.Path, a.Path) && b.Hash == a.Hash {
			return 1, p.land(b, a.Offset)
		}
	}
	for _, b := range p.Blocks {
		if b.Hash == a.Hash {
			return 2, p.land(b, a.Offset)
		}
	}
	for _, b := range p.Blocks {
		if samePath(b.Path, a.Path) {
			return 3, p.land(b, minInt(a.Offset, b.Len))
		}
	}
	prev := -1
	for i, b := range p.Blocks {
		if pathLess(b.Path, a.Path) {
			prev = i
		}
	}
	if prev >= 0 {
		return 4, p.Blocks[prev].First
	}
	return 5, 0
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
