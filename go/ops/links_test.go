package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"
)

// TestLinkVectors runs the shared link resolution vectors
// (vectors/links/cases.json) against the Go resolver.
func TestLinkVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "links", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Books       map[string][]string `json:"books"`
		DefaultExts []string            `json:"default_exts"`
		Cases       []struct {
			Name   string    `json:"name"`
			Files  string    `json:"files"`
			From   string    `json:"from"`
			Target string    `json:"target"`
			Exts   *[]string `json:"exts"`
			Expect *string   `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	idx := map[string]*LinkIndex{}
	for k, v := range doc.Books {
		idx[k] = NewLinkIndex(v)
	}
	for _, c := range doc.Cases {
		exts := doc.DefaultExts
		if c.Exts != nil {
			exts = *c.Exts
			if exts == nil {
				exts = []string{}
			}
		}
		got, _, ok := idx[c.Files].Resolve(c.From, c.Target, exts)
		switch {
		case c.Expect == nil && ok:
			t.Errorf("%s: got %q, want nothing", c.Name, got)
		case c.Expect != nil && (!ok || got != *c.Expect):
			t.Errorf("%s: got %q (%v), want %q", c.Name, got, ok, *c.Expect)
		}
	}
}

func TestLinkAmbiguityAndForms(t *testing.T) {
	ix := NewLinkIndex([]string{"a/nota.md", "b/nota.md", "Formatação/Texto e citações.md", "Projetos/Mapa.canvas", "x (1).md"})
	if p, amb, ok := ix.Resolve("raiz.md", "nota", nil); !ok || !amb || p != "a/nota.md" {
		t.Errorf("ambiguous: %q %v %v", p, amb, ok)
	}
	if p, amb, _ := ix.Resolve("a/q.md", "nota", nil); amb || p != "a/nota.md" {
		t.Errorf("relative hit is not ambiguous: %q %v", p, amb)
	}
	if s, _ := ix.ShortestWikiTarget("raiz.md", "b/nota.md"); s != "b/nota" {
		t.Errorf("shortest %q", s)
	}
	if s, _ := ix.ShortestWikiTarget("raiz.md", "Projetos/Mapa.canvas"); s != "Mapa.canvas" {
		t.Errorf("shortest canvas %q", s)
	}
	if d := MarkdownDest("Comece aqui.md", "Formatação/Texto e citações.md", "Título", true); d != "<Formatação/Texto e citações.md#Título>" {
		t.Errorf("dest %q", d)
	}
	if d := MarkdownDest("a/b/c.md", "a/x.md", "", false); d != "../x.md" {
		t.Errorf("dest %q", d)
	}
	if d := MarkdownDest("a/c.md", "x (1).md", "", false); d != "<../x (1).md>" {
		t.Errorf("dest %q", d)
	}
	if p, ok := ix.ResolveMarkdown("Formatação/y.md", "<Texto e citações.md#Título>"); !ok || p != "Formatação/Texto e citações.md" {
		t.Errorf("md %q", p)
	}
	if _, ok := ix.ResolveMarkdown("raiz.md", "Texto e citações.md"); ok {
		t.Errorf("markdown links are exact")
	}
	if p, ok := ix.ResolveMarkdown("a/q.md", "/Formata%C3%A7%C3%A3o/Texto%20e%20cita%C3%A7%C3%B5es.md"); !ok || p != "Formatação/Texto e citações.md" {
		t.Errorf("rooted encoded %q", p)
	}
	if NFDKey("Ação") != NFDKey("Ação") || NFDKey("Ação") == NFDKey("Acao") {
		t.Errorf("nfd key")
	}
	if NFDKey("한") != "한" {
		t.Errorf("hangul")
	}
}

// Every destination lumi writes must resolve back to the file it names,
// whatever the name holds (LUMI-337).
func TestMarkdownDestRoundTrip(t *testing.T) {
	names := []string{"x.png", "a b (1).png", "Pôr do sol.png", "a#b.png", "o que?.png", "a%20b.png", "a%23b.png", "100%.png", "100% de #1.png", "%zz %20.png", "C# notas/x.png", "a<b>.png", "foto:1.png", "https:/other.example/x.png", "a`b.png", "`x` 100%.png", "c:#`.png"}
	for _, n := range names {
		// the decoded twin must not capture the link
		ix := NewLinkIndex([]string{n, "a b.png", "%zz  .png"})
		for _, from := range []string{"n.md", "p/q/n.md"} {
			d := MarkdownDest(from, n, "Fim", true)
			if got, ok := ix.ResolveMarkdown(from, d); !ok || got != n {
				t.Errorf("%s from %s: %s resolves to %q", n, from, d, got)
			}
		}
		// the whole link reads back, next to another one like it
		link := MarkdownLink("n.md", n, n, "", false)
		if ls := ScanLinks("!"+link+" e "+link+"\n", 0); len(ls) != 2 || unescapeMD(ls[0].Label) != n || !isInternalDest(ls[1].Dest) {
			t.Errorf("%s: %s does not scan as a link: %+v", n, link, ls)
		}
		// there and back through note.move, in both written forms
		for _, dest := range []string{MarkdownDest("n.md", n, "", false), notScheme(encodeDestPath(n)), "<" + notScheme(encodeDestPath(n)) + ">"} {
			text := "![x](" + dest + ")\n"
			in := MultiIn{Notes: map[string]NoteIn{"n.md": {Text: text}}, Paths: []string{n, "a b.png"}}
			out, err := RunMulti("note.move", in, []byte(`{"path":"n.md","to":"p/q/n.md"}`), Ctx{})
			if err != nil {
				t.Fatal(err)
			}
			moved, aerr := ApplyWire(text, out.Steps[0].Edits)
			if aerr != nil {
				t.Fatal(aerr)
			}
			ls := ScanLinks(moved, 0)
			if len(ls) != 1 {
				t.Fatalf("%s: %q", n, moved)
			}
			if got, ok := ix.ResolveMarkdown("p/q/n.md", ls[0].Dest); !ok || got != n {
				t.Errorf("%s moved: %q resolves to %q", n, moved, got)
			}
		}
	}
}

// Moving a folder with relink "own", in any order, keeps every link between
// the moved notes, whatever the depth (SPEC-OPS §7.8).
func TestNoteMoveOwnFolder(t *testing.T) {
	orders := [][]string{{"a", "b", "c"}, {"c", "b", "a"}, {"b", "a", "c"}, {"a", "c", "b"}}
	for _, dest := range []string{"New", "x/y/New"} {
		for _, order := range orders {
			in := MultiIn{Notes: map[string]NoteIn{
				"Old/a.md": {Text: "[b](b.md) [c](<c.md#Fim>) ![i](../att/i.png)\n"},
				"Old/b.md": {Text: "[a](a.md) [c](/Old/c.md) [o](../out.md)\n"},
				"Old/c.md": {Text: "[a](./a.md) [b](../Old/b.md)\n"},
				"out.md":   {Text: "[a](Old/a.md)\n"},
			}, Paths: []string{"att/i.png"}}
			ctx := Ctx{}
			for _, s := range order {
				args := `{"path":"Old/` + s + `.md","to":"` + dest + "/" + s + `.md","relink":"own"}`
				out, err := RunMulti("note.move", in, []byte(args), ctx)
				if err != nil {
					t.Fatal(err)
				}
				after, aerr := ApplyMultiOutput(in.Notes, out)
				if aerr != nil {
					t.Fatal(aerr)
				}
				in.Notes = after
				ctx.Moved = append(ctx.Moved, NoteMove{From: "Old/" + s + ".md", To: dest + "/" + s + ".md"})
			}
			if got := in.Notes["out.md"].Text; got != "[a](Old/a.md)\n" {
				t.Errorf("another note changed: %q", got)
			}
			ix := NewLinkIndex(linkFiles(&in))
			for note, want := range map[string][]string{
				"a.md": {dest + "/b.md", dest + "/c.md", "att/i.png"},
				"b.md": {dest + "/a.md", dest + "/c.md", "out.md"},
				"c.md": {dest + "/a.md", dest + "/b.md"},
			} {
				text := in.Notes[dest+"/"+note].Text
				for i, l := range ScanLinks(text, 0) {
					if got, _ := ix.ResolveMarkdown(dest+"/"+note, l.Dest); got != want[i] {
						t.Errorf("%s %v: %s %q resolves to %q, want %q", dest, order, note, text, got, want[i])
					}
				}
			}
		}
	}
}

func TestFragmentTicks(t *testing.T) {
	for f, want := range map[string]string{"Usar `go`": "Usar %60go%60", "100% `x`": "100%25 %60x%60", "a%20`b": "a%20%60b", "100%": "100%"} {
		if got := escapeFragTicks(f); got != want {
			t.Errorf("%q: %q, want %q", f, got, want)
		}
	}
}

func TestScanLinks(t *testing.T) {
	text := "a [[x#H|al]] `[[no]]` ![[img.png|400]] [t](<a b.md#c>) [u](x.md \"t\")\n```\n[[fence]]\n```\n\\[[esc]] [e](https://x.y) [[#Self]]\n"
	ls := ScanLinks(text, 0)
	var got []string
	for _, l := range ls {
		got = append(got, text[l.Start:l.End])
	}
	want := []string{"[[x#H|al]]", "![[img.png|400]]", "[t](<a b.md#c>)", `[u](x.md "t")`, "[e](https://x.y)", "[[#Self]]"}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %q want %q", i, got[i], want[i])
		}
	}
	if l := ls[0]; l.Target != "x" || l.Frag != "H" || l.Alias != "al" {
		t.Errorf("wiki parts %+v", l)
	}
	if l := ls[3]; l.Dest != "x.md" {
		t.Errorf("dest %q", l.Dest)
	}
}

// FuzzLinksConvert: any text, both directions: the scanner's spans are in
// bounds and the planned edits apply and invert.
func FuzzLinksConvert(f *testing.F) {
	for _, s := range []string{"[[a]] [b](c.md) ![[d#e|1]]", "`[[x]]` [[y|", "[t](<a b.md#c>) [u](x.md \"t\")", "```\n[[z]]\n```\n[[a]]"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if !utf8.ValidString(text) {
			return // note texts are UTF-8 (Yjs, files)
		}
		for _, l := range ScanLinks(text, 0) {
			if l.Start < 0 || l.End > len(text) || l.Start >= l.End {
				t.Fatalf("bad span %+v", l)
			}
		}
		for _, to := range []string{"markdown", "wiki"} {
			in := MultiIn{Notes: map[string]NoteIn{"n.md": {Text: text}}, Paths: []string{"a.md", "c.md", "x/y.md"}}
			out, err := RunMulti("links.convert", in, json.RawMessage(`{"to":"`+to+`","scope":"note","note":"n.md","include_embeds":true}`), Ctx{})
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range out.Steps {
				next, aerr := ApplyWire(text, s.Edits)
				if aerr != nil {
					t.Fatal(aerr)
				}
				if back, _ := ApplyWire(next, s.Inverse); back != text {
					t.Fatalf("inverse does not restore")
				}
			}
		}
	})
}

// TestLinksOutOfTheBook runs vectors/links/out.cases.json (SPEC.md, "Note
// files", NF14).
func TestLinksOutOfTheBook(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "links", "out.cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Files       []string `json:"files"`
		DefaultExts []string `json:"default_exts"`
		Cases       []struct {
			Name, Kind, From, Target string
			Expect                   *string
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	ix := NewLinkIndex(doc.Files)
	for _, c := range doc.Cases {
		var got string
		var ok bool
		switch c.Kind {
		case "markdown":
			got, ok = ix.ResolveMarkdown(c.From, c.Target)
		case "wiki":
			got, _, ok = ix.Resolve(c.From, c.Target, doc.DefaultExts)
		case "embed":
			got, _, ok = ix.Resolve(c.From, c.Target, []string{})
		default:
			t.Fatalf("%s: kind %q", c.Name, c.Kind)
		}
		if ok != (c.Expect != nil) || ok && got != *c.Expect {
			t.Errorf("%s: got %q %v", c.Name, got, ok)
		}
	}
}
