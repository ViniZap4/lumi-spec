package ops

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
)

// moveAll applies a plan to every note of the book: notes at their new
// paths, and the counts. It checks that Note is pure and that the inverse
// restores the note.
func moveAll(t testing.TB, in MultiIn, moves []NoteMove, ctx Ctx) (MultiIn, map[string]NoteRewrite, *OpError) {
	t.Helper()
	p, err := NewMovePlan(in, moves, ctx)
	if err != nil {
		return MultiIn{}, nil, err
	}
	out := MultiIn{Notes: map[string]NoteIn{}, Paths: p.mapAll(in.Paths)}
	done := map[string]NoteRewrite{}
	for f, n := range in.Notes {
		r, err := p.Note(f, n.Text, n.Meta)
		if err != nil {
			t.Fatal(err)
		}
		if again, _ := p.Note(f, n.Text, n.Meta); !reflect.DeepEqual(r, again) {
			t.Fatalf("%s: a second call differs", f)
		}
		text, aerr := ApplyWire(n.Text, r.Edits)
		if aerr != nil {
			t.Fatal(aerr)
		}
		if back, _ := ApplyWire(text, r.Inverse); back != n.Text {
			t.Fatalf("%s: the inverse does not restore the text", f)
		}
		m := NoteIn{Text: text, Kind: n.Kind, Meta: n.Meta}
		if r.Meta != nil {
			m.Meta = ApplyMeta(n.Meta, r.Meta)
			if back := ApplyMeta(m.Meta, r.MetaInverse); !reflect.DeepEqual(normMeta(back), normMeta(n.Meta)) {
				t.Fatalf("%s: the meta inverse gives %v, want %v", f, back, n.Meta)
			}
		}
		out.Notes[r.Path] = m
		done[f] = r
	}
	return out, done, nil
}

func normMeta(m map[string]any) map[string]any {
	b, _ := json.Marshal(m)
	out := map[string]any{}
	_ = json.Unmarshal(b, &out)
	return out
}

// moveOneByOne makes the moves in order: note.move for a note, a plan of one
// for an attachment, which note.move does not move.
func moveOneByOne(t testing.TB, in MultiIn, moves []NoteMove, ctx Ctx) (MultiIn, *OpError) {
	t.Helper()
	for _, m := range moves {
		if _, ok := in.Notes[m.From]; !ok {
			next, _, err := moveAll(t, in, []NoteMove{m}, ctx)
			if err != nil {
				return in, err
			}
			in = next
			continue
		}
		args, _ := json.Marshal(map[string]string{"path": m.From, "to": m.To})
		out, err := RunMulti("note.move", in, args, ctx)
		if err != nil {
			return in, err
		}
		notes, aerr := ApplyMultiOutput(in.Notes, out)
		if aerr != nil {
			t.Fatal(aerr)
		}
		in = MultiIn{Notes: notes, Paths: in.Paths}
	}
	return in, nil
}

func diffBooks(a, b MultiIn) string {
	var ks []string
	for k := range a.Notes {
		ks = append(ks, k)
	}
	for k := range b.Notes {
		if _, ok := a.Notes[k]; !ok {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	for _, k := range ks {
		x, okx := a.Notes[k]
		y, oky := b.Notes[k]
		if okx != oky || x.Text != y.Text || !reflect.DeepEqual(normMeta(x.Meta), normMeta(y.Meta)) {
			return fmt.Sprintf("%s:\n at once    %v %q %v\n one by one %v %q %v", k, okx, x.Text, x.Meta, oky, y.Text, y.Meta)
		}
	}
	return ""
}

func TestMovePlanVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "links", "moves.cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			Name     string            `json:"name"`
			Ctx      Ctx               `json:"ctx"`
			Folder   *NoteMove         `json:"folder"`
			Moves    []NoteMove        `json:"moves"`
			Notes    map[string]NoteIn `json:"notes"`
			Paths    []string          `json:"paths"`
			OneByOne bool              `json:"one_by_one"`
			Expect   struct {
				Error string `json:"error"`
				Notes map[string]struct {
					Text  string     `json:"text"`
					Count int        `json:"count"`
					Left  int        `json:"left"`
					Meta  *MetaPatch `json:"meta"`
				} `json:"notes"`
			} `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range doc.Cases {
		t.Run(c.Name, func(t *testing.T) {
			in := MultiIn{Notes: c.Notes, Paths: c.Paths}
			moves := c.Moves
			if c.Folder != nil {
				for _, f := range linkFiles(&in) {
					if rest, ok := strings.CutPrefix(f, c.Folder.From+"/"); ok {
						moves = append(moves, NoteMove{From: f, To: c.Folder.To + "/" + rest})
					}
				}
			}
			got, done, oerr := moveAll(t, in, moves, c.Ctx)
			if c.Expect.Error != "" {
				if oerr == nil || oerr.Code != c.Expect.Error {
					t.Fatalf("want error %s, got %v", c.Expect.Error, oerr)
				}
				return
			}
			if oerr != nil {
				t.Fatal(oerr)
			}
			for from, r := range done {
				w, listed := c.Expect.Notes[r.Path]
				switch {
				case !listed && (!r.Empty() || r.Count+r.Left != 0):
					t.Errorf("%s changed: %q", r.Path, got.Notes[r.Path].Text)
				case listed && (got.Notes[r.Path].Text != w.Text || r.Count != w.Count || r.Left != w.Left):
					t.Errorf("%s:\n got  %d %q\n want %d %q", from, r.Count, got.Notes[r.Path].Text, w.Count, w.Text)
				}
				if listed {
					wm, _ := json.Marshal(w.Meta)
					jsonEq(t, from+" meta", r.Meta, wm)
				}
			}
			one, serr := moveOneByOne(t, in, moves, c.Ctx)
			same := serr == nil && diffBooks(got, one) == ""
			if same != c.OneByOne {
				t.Errorf("one by one the same: %v, the case says %v (%v)\n%s", same, c.OneByOne, serr, diffBooks(got, one))
			}
		})
	}
}

// ---- random books -------------------------------------------------------------------

var (
	mvDirs  = []string{"", "Old", "Old/sub", "Sib", "Sib/a b", "Z"}
	mvStems = []string{"a", "b c", "Ação", "p (1)", "x#1", "100%", "a%20b", "n:1", "q`t"}
)

type mvBook struct {
	in    MultiIn
	files []string
}

// randBook writes links lumi's own way (loose: also `./`, needless escapes
// and names that repeat between folders).
func randBook(r *rand.Rand, inline, loose bool) mvBook {
	var notes, atts []string
	seen := map[string]bool{}
	for i := 0; i < 3+r.Intn(6); i++ {
		stem := mvStems[r.Intn(len(mvStems))]
		if !loose { // one name per book: wikilinks have one shortest form
			stem = fmt.Sprintf("%s%d", stem, i)
		}
		ext := []string{".md", ".md", ".md", ".canvas", ".png"}[r.Intn(5)]
		p := path.Join(mvDirs[r.Intn(len(mvDirs))], stem+ext)
		if seen[p] {
			continue
		}
		seen[p] = true
		if ext == ".png" {
			atts = append(atts, p)
		} else {
			notes = append(notes, p)
		}
	}
	files := append(append([]string{}, notes...), atts...)
	sort.Strings(files)
	ix := NewLinkIndex(files)
	b := mvBook{in: MultiIn{Notes: map[string]NoteIn{}, Paths: atts}, files: files}
	kinds := map[string]bool{}
	for _, n := range notes {
		kinds[n] = strings.HasSuffix(n, ".md") && r.Intn(2) == 0
	}
	for _, n := range notes {
		var sb strings.Builder
		if strings.HasSuffix(n, ".canvas") {
			sb.WriteString(`{"nodes":[`)
			for i := 0; i < r.Intn(3); i++ {
				if i > 0 {
					sb.WriteString(",")
				}
				f := files[r.Intn(len(files))]
				fmt.Fprintf(&sb, `{"id":"%d","type":"file","file":%s}`, i, jsQuote(f))
			}
			sb.WriteString(`],"edges":[]}`)
			b.in.Notes[n] = NoteIn{Text: sb.String()}
			continue
		}
		meta := map[string]any{}
		if kinds[n] {
			meta["lumi"] = "issue"
			for _, f := range notes {
				if kinds[f] && f != n && r.Intn(2) == 0 {
					meta["parent"] = refPath(f)
				}
			}
		}
		for i := 0; i < r.Intn(5); i++ {
			f := files[r.Intn(len(files))]
			d := MarkdownDest(n, f, "Fim", r.Intn(4) == 0)
			switch r.Intn(6) {
			case 0:
				if w, ok := ix.ShortestWikiTarget(n, f); ok {
					sb.WriteString("[[" + w + "|x]] ")
				}
			case 1:
				if w, ok := ix.FullWikiTarget(n, f); ok {
					sb.WriteString("![[" + w + "]]\n")
				}
			case 2:
				if d[0] != '<' {
					d = "<" + d + ">"
				}
				sb.WriteString("![i](" + d + ") ")
			case 3:
				if loose {
					d = "./" + encodeDestPath(RelLinkPath(n, f))
				}
				sb.WriteString("[l](" + d + ") ")
			case 4:
				if loose {
					d = "</" + escapeDestPath(f, true) + ">"
				}
				sb.WriteString("[r](" + d + ") ")
			default:
				sb.WriteString("[t](" + d + " \"T\") ")
			}
		}
		sb.WriteString("fim\n")
		note := NoteIn{Text: sb.String(), Meta: meta}
		if inline {
			note = NoteIn{Text: Apply(sb.String(), planMetaInline(sb.String(), MetaPatch{Set: meta}))}
		}
		b.in.Notes[n] = note
	}
	return b
}

func under(files []string, from, to string) (ms []NoteMove) {
	for _, f := range files {
		if rest, ok := strings.CutPrefix(f, from+"/"); ok {
			ms = append(ms, NoteMove{From: f, To: to + "/" + rest})
		}
	}
	return ms
}

// randMoves gives moves that happen at once, and the same ones as steps
// that can be made one at a time.
func randMoves(r *rand.Rand, b mvBook) (once, steps []NoteMove) {
	switch r.Intn(4) {
	case 0: // a folder, with its attachments
		once = under(b.files, "Old", []string{"New", "Z/d e/New", "C# 1", "Old2"}[r.Intn(4)])
		steps = append(steps, once...)
		r.Shuffle(len(steps), func(i, j int) { steps[i], steps[j] = steps[j], steps[i] })
	case 1: // a folder leaves and another takes its name
		a, c := under(b.files, "Sib", "Gone/x"), under(b.files, "Old", "Sib")
		once, steps = append(append(once, c...), a...), append(append(steps, a...), c...)
	case 2: // two folders swap names
		x, y := under(b.files, "Sib", "Old"), under(b.files, "Old", "Sib")
		once = append(append(once, x...), y...)
		steps = append(steps, under(b.files, "Sib", "Tmp")...)
		steps = append(steps, y...)
		for _, m := range x {
			steps = append(steps, NoteMove{From: "Tmp/" + strings.TrimPrefix(m.From, "Sib/"), To: m.To})
		}
	default: // some files get other names and folders
		for i, f := range b.files {
			if r.Intn(2) == 0 {
				once = append(once, NoteMove{From: f, To: path.Join(mvDirs[r.Intn(len(mvDirs))], fmt.Sprintf("new%d%s", i, path.Ext(f)))})
			}
		}
		steps = once
	}
	return once, steps
}

func mvRounds() int {
	if testing.Short() {
		return 500
	}
	return 6000
}

// plainDests writes every markdown destination in its plain generated form:
// no `<…>` and no escape it does not need. One move at a time leaves those
// behind when a path on the way there needed them.
func plainDests(in MultiIn, inline bool) MultiIn {
	ctx := &Ctx{}
	if inline {
		ctx.Frontmatter = FrontmatterInline
	}
	out := MultiIn{Notes: map[string]NoteIn{}, Paths: in.Paths}
	for p, n := range in.Notes {
		if isMarkdownNote(p) {
			ls := ScanLinks(n.Text, bodyStart(n.Text, ctx))
			for k := len(ls) - 1; k >= 0; k-- {
				if l := ls[k]; !l.Wiki && isInternalDest(l.Dest) {
					d, frag, hasFrag := mdDestParts(l.Dest)
					d, _ = decodePercent(unescapeMD(d))
					if d = escapeDestPath(d, false); hasFrag {
						d += "#" + frag
					}
					n.Text = n.Text[:l.DestStart] + wrapDest(d) + n.Text[l.DestEnd:]
				}
			}
		}
		out.Notes[p] = n
	}
	return out
}

// At once equals one note.move per move, in every text and frontmatter:
// byte for byte in the books whose names need no `<…>`, and in
// the plain form of plainDests in the others.
func TestMovePlanLikeOneByOne(t *testing.T) {
	moved, exact := 0, 0
	for seed := 0; seed < mvRounds(); seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		ctx := Ctx{}
		if seed%2 == 0 {
			ctx.Frontmatter = FrontmatterInline
		}
		b := randBook(r, seed%2 == 0, false)
		once, steps := randMoves(r, b)
		if len(once) == 0 {
			continue
		}
		moved++
		got, _, err := moveAll(t, b.in, once, ctx)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		want, err := moveOneByOne(t, b.in, steps, ctx)
		if err != nil {
			t.Fatalf("seed %d: one by one: %v", seed, err)
		}
		needs := false
		for _, m := range append(append([]NoteMove{}, once...), steps...) {
			needs = needs || strings.ContainsAny(m.From+m.To, " ()")
		}
		for _, f := range b.files {
			needs = needs || strings.ContainsAny(f, " ()")
		}
		if needs {
			got, want = plainDests(got, seed%2 == 0), plainDests(want, seed%2 == 0)
		} else {
			exact++
		}
		if d := diffBooks(got, want); d != "" {
			t.Fatalf("seed %d, moves %v\nbefore %v\n%s", seed, once, b.in.Notes, d)
		}
	}
	if moved < mvRounds()/2 || exact < mvRounds()/20 {
		t.Errorf("only %d books moved something, %d compared byte for byte", moved, exact)
	}
}

// Whatever the form of the links and however names repeat, every link still
// finds its file.
func TestMovePlanKeepsEveryTarget(t *testing.T) {
	targets := func(in MultiIn, inline bool, note string, ix *LinkIndex) (out []string) {
		text := in.Notes[note].Text
		if strings.HasSuffix(note, ".canvas") {
			var c struct{ Nodes []struct{ File string } }
			if err := json.Unmarshal([]byte(text), &c); err != nil {
				t.Fatal(err)
			}
			for _, n := range c.Nodes {
				out = append(out, n.File)
			}
			return out
		}
		meta := in.Notes[note].Meta
		if inline {
			meta = ReadFrontmatter(text)
		}
		if p, ok := meta["parent"].(string); ok {
			out = append(out, p)
		}
		for _, l := range ScanLinks(text, bodyStart(text, &Ctx{Frontmatter: map[bool]string{true: FrontmatterInline}[inline]})) {
			p, ok := "", false
			if l.Wiki {
				p, _, ok = ix.Resolve(note, l.Target, nil)
			} else {
				p, ok = ix.ResolveMarkdown(note, l.Dest)
			}
			if !ok {
				p = "?"
			}
			out = append(out, p)
		}
		return out
	}
	for seed := 0; seed < mvRounds(); seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		inline := seed%2 == 0
		ctx := Ctx{}
		if inline {
			ctx.Frontmatter = FrontmatterInline
		}
		b := randBook(r, inline, true)
		once, _ := randMoves(r, b)
		if len(once) == 0 {
			continue
		}
		got, done, err := moveAll(t, b.in, once, ctx)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		to := map[string]string{}
		for _, m := range once {
			to[m.From] = m.To
		}
		before, after := NewLinkIndex(linkFiles(&b.in)), NewLinkIndex(linkFiles(&got))
		for n := range b.in.Notes {
			left := done[n].Left
			was, is := targets(b.in, inline, n, before), targets(got, inline, done[n].Path, after)
			for i, w := range was {
				if m, ok := to[w]; ok {
					w = m
				}
				if i < len(is) && is[i] != w && left > 0 {
					left-- // a transclusion nothing can name: counted
					continue
				}
				if i >= len(is) || is[i] != w {
					t.Fatalf("seed %d %v\n%s %q → %q\nlink %d: %v, want %s", seed, once, n, b.in.Notes[n].Text, got.Notes[done[n].Path].Text, i, is, w)
				}
			}
		}
	}
}

// Note reads the plan and changes nothing in it (run with -race).
func TestMovePlanNoteInParallel(t *testing.T) {
	in, moves := bigBook(200)
	p, err := NewMovePlan(in, moves, Ctx{})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for f, n := range in.Notes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r, err := p.Note(f, n.Text, n.Meta); err != nil || r.Count == 0 {
				t.Errorf("%s: %d links, %v", f, r.Count, err)
			}
		}()
	}
	wg.Wait()
}

// bigBook is a book of n notes, half of them in the folder that moves.
func bigBook(n int) (MultiIn, []NoteMove) {
	in := MultiIn{Notes: map[string]NoteIn{}}
	name := func(i int) string { return fmt.Sprintf("%s/%d/Nota %d.md", []string{"Old", "Rest"}[i%2], i%50, i) }
	for i := 0; i < n; i++ {
		var sb strings.Builder
		for k := 1; k <= 5; k++ {
			sb.WriteString("Um parágrafo com texto. [n](" + MarkdownDest(name(i), name((i+k*7)%n), "", false) + ") e [[" + linkStem(name((i+k*13)%n)) + "]]\n")
		}
		in.Notes[name(i)] = NoteIn{Text: sb.String(), Meta: map[string]any{"title": "x"}}
	}
	return in, under(linkFiles(&in), "Old", "Novo/lugar")
}

func BenchmarkMovePlan(b *testing.B) {
	for _, n := range []int{3000, 6000, 12000} {
		in, moves := bigBook(n)
		b.Run(fmt.Sprintf("build-%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, err := NewMovePlan(in, moves, Ctx{}); err != nil {
					b.Fatal(err)
				}
			}
		})
		p, _ := NewMovePlan(in, moves, Ctx{})
		b.Run(fmt.Sprintf("notes-%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				for f, x := range in.Notes {
					if _, err := p.Note(f, x.Text, x.Meta); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
