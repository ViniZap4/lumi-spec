package themes

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const vdir = "../../vectors/themes/"

func load(t *testing.T, name string, v any) {
	t.Helper()
	if err := json.Unmarshal(read(t, vdir+name), v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// near compares two JSON values: colours within 1 per channel and numbers within
// 0.01, because powers round differently between machines (§11).
func near(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k := range x {
			if _, ok := y[k]; !ok || !near(x[k], y[k]) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		return ok && slices.EqualFunc(x, y, near)
	case float64:
		y, ok := b.(float64)
		return ok && math.Abs(x-y) <= 0.0101
	case string:
		y, ok := b.(string)
		if ok && reHex.MatchString(x) && reHex.MatchString(y) {
			p, q := hexRGB(x), hexRGB(y)
			return math.Abs(p[0]-q[0]) <= 1 && math.Abs(p[1]-q[1]) <= 1 && math.Abs(p[2]-q[2]) <= 1
		}
		return ok && x == y
	}
	return a == b
}

func same(t *testing.T, name string, got any, want json.RawMessage) {
	t.Helper()
	g, _ := json.Marshal(got)
	var gv, wv any
	_ = json.Unmarshal(g, &gv)
	_ = json.Unmarshal(want, &wv)
	if !near(gv, wv) {
		t.Errorf("%s:\n got  %s\n want %s", name, g, want)
	}
}

type result struct {
	File     *File  `json:"file,omitempty"`
	Theme    *Theme `json:"theme,omitempty"`
	Errors   []Diag `json:"errors,omitempty"`
	Warnings []Diag `json:"warnings,omitempty"`
}

func TestTextCases(t *testing.T) {
	for _, name := range []string{"parse", "resolve", "legacy"} {
		var f struct {
			Cases []struct {
				Name, Stem, Text string
				Pad              int
				Expect           json.RawMessage
			}
		}
		load(t, name+".cases.json", &f)
		for _, c := range f.Cases {
			if c.Stem == "" {
				c.Stem = "case"
			}
			text := []byte(c.Text + strings.Repeat("#", max(0, c.Pad-len(c.Text))))
			var r result
			if name == "parse" {
				r.File, r.Errors, r.Warnings = Parse(text, c.Stem)
			} else {
				r.Theme, r.Errors, r.Warnings = Load(text, c.Stem)
			}
			same(t, name+": "+c.Name, r, c.Expect)
			if r.File != nil && !r.File.Legacy {
				again, errs, _ := Parse([]byte(Write(r.File)), "other")
				a, _ := json.Marshal(r.File)
				b, _ := json.Marshal(again)
				if errs != nil || string(a) != string(b) {
					t.Errorf("%s: Write does not round trip\n %s\n %s", c.Name, a, b)
				}
			}
		}
		t.Logf("%d %s cases", len(f.Cases), name)
	}
}

func TestChooseCases(t *testing.T) {
	var f struct {
		Cases []struct {
			Name, Slot, ID string
			Files          []Source
			Expect         struct{ Choice, Entries json.RawMessage }
		}
		Free struct {
			Taken, Named []string
			Cases        []struct{ ID, Expect string }
		} `json:"free_id"`
	}
	load(t, "choose.cases.json", &f)
	for _, c := range f.Cases {
		e := List(c.Files)
		same(t, c.Name, e, c.Expect.Entries)
		same(t, c.Name, Choose(e, c.Slot, c.ID), c.Expect.Choice)
	}
	for _, c := range f.Free.Cases {
		if got := FreeID(c.ID, func(s string) bool { return slices.Contains(f.Free.Taken, s) || slices.Contains(f.Free.Named, s) }); got != c.Expect {
			t.Errorf("FreeID(%s) = %s, want %s", c.ID, got, c.Expect)
		}
	}
}

// A file that carries the id a setting is missing must not switch itself on.
func TestAddedThemeNeverActivates(t *testing.T) {
	entries := List([]Source{{Name: "a.yaml", Text: "lumi-theme: 1\nid: serra\nname: X\nextends: nord\n"}})
	taken := Taken(entries, []string{"sumida", "tokyo-night"})
	for id, want := range map[string]string{"sumida": "sumida-2", "serra": "serra-2", "dracula": "dracula-2", "nova": "nova"} {
		got := FreeID(id, taken)
		if got != want {
			t.Errorf("%s is saved as %s, want %s", id, got, want)
		}
		if c := Choose(entries, "dark", "sumida"); c.ID == got {
			t.Errorf("adding %s changed the theme in use", id)
		}
	}
}

// §7 with §10: an older file is never refused for its text, so it must be readable
// and say what changed, whatever its two colours are.
func TestLegacyTextIsAlwaysReadable(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for range 3000 {
		bg := fmt.Sprintf("#%06x", r.Intn(1<<24))
		text := Mix(fmt.Sprintf("#%06x", r.Intn(1<<24)), bg, r.Float64())
		f := &File{ID: "x", Name: "x", Legacy: true, Slots: map[string]string{"background": bg, "text": text, "primary": "#ff9e64"}}
		th, _, warns := Resolve(f)
		if th == nil || Contrast(th.Slots["text"], bg) < 4.5 {
			t.Fatalf("%s on %s is not readable", text, bg)
		}
		warned := slices.ContainsFunc(warns, func(d Diag) bool { return d.Code == "contrast" && d.Key == "text" })
		if warned != (Contrast(text, bg) < 4.5) {
			t.Errorf("%s on %s: warned %v", text, bg, warned)
		}
	}
}

func TestDetectCases(t *testing.T) {
	var f struct {
		Cases []struct{ Name, Text, Expect string }
	}
	load(t, "detect.cases.json", &f)
	for _, c := range f.Cases {
		if got := Detect([]byte(c.Text)); got != c.Expect {
			t.Errorf("%s: %q, want %q", c.Name, got, c.Expect)
		}
	}
}

func TestImportCases(t *testing.T) {
	var f struct {
		Cases []struct {
			Name, File, Text string
			Expect           struct {
				Format string
				Error  *Diag
				Themes json.RawMessage
			}
		}
	}
	load(t, "import.cases.json", &f)
	for _, c := range f.Cases {
		format, list, fail := Import([]byte(c.Text), c.File)
		if format != c.Expect.Format || fmt.Sprint(fail) != fmt.Sprint(c.Expect.Error) {
			t.Errorf("%s: %s %v, want %s %v", c.Name, format, fail, c.Expect.Format, c.Expect.Error)
			continue
		}
		var want []Imported
		_ = json.Unmarshal(c.Expect.Themes, &want)
		if len(want) != len(list) {
			t.Fatalf("%s: %d themes, want %d", c.Name, len(list), len(want))
		}
		for i, im := range list {
			g, _, _ := Parse([]byte(im.Text), "x")
			w, _, _ := Parse([]byte(want[i].Text), "x")
			b, _ := json.Marshal(w)
			same(t, c.Name, g, b)
			b, _ = json.Marshal(want[i].From)
			same(t, c.Name, im.From, b)
			if _, errs, _ := Load([]byte(im.Text), "x"); errs != nil {
				t.Errorf("%s: the imported file is refused: %v", c.Name, errs)
			}
		}
	}
}

// Trailing commas are cleared in place: a copy of the text for each one made a file
// of 1 MiB take quadratic time.
func TestStripJSONCTrailingCommas(t *testing.T) {
	const n = 2000
	in, want := strings.Repeat("[1,],", n), strings.Repeat("[1 ],", n)
	if got, err := stripJSONC(in); err != nil || got != want {
		t.Fatalf("wrong text, %v", err)
	}
	if got := testing.AllocsPerRun(5, func() { _, _ = stripJSONC(in) }); got > 10 {
		t.Errorf("%v allocations for %d trailing commas", got, n)
	}
}

func TestBuiltinVectors(t *testing.T) {
	var f struct {
		Themes []struct {
			ID    string
			Ink4  json.RawMessage `json:"ink-4"`
			Tones json.RawMessage
		}
	}
	load(t, "builtin.json", &f)
	if len(f.Themes) != len(Default().Themes) {
		t.Fatalf("%d themes, the catalogue has %d: run cmd/genthemes", len(f.Themes), len(Default().Themes))
	}
	for i, w := range f.Themes {
		th, _, _ := Resolve(Default().Themes[i].File())
		if th.ID != w.ID {
			t.Fatalf("theme %d is %s, want %s", i, w.ID, th.ID)
		}
		same(t, w.ID, th.Tones, w.Tones)
		same(t, w.ID, th.Ink4, w.Ink4)
	}
}

// Every code the package can give has a message, and both languages use the same fields.
func TestMessages(t *testing.T) {
	var m map[string]json.RawMessage
	load(t, "messages.json", &m)
	field := regexp.MustCompile(`\{[a-z]+\}`)
	codes := map[string]bool{}
	for _, group := range []string{"errors", "warnings", "notices", "import"} {
		var list []struct {
			Code string
			En   string
			Pt   string `json:"pt-BR"`
		}
		if err := json.Unmarshal(m[group], &list); err != nil {
			t.Fatal(err)
		}
		for _, x := range list {
			codes[x.Code] = true
			a, b := field.FindAllString(x.En, -1), field.FindAllString(x.Pt, -1)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				t.Errorf("%s: fields differ: %v %v", x.Code, a, b)
			}
		}
	}
	use := regexp.MustCompile(`(?:Code: |fail\()"([a-z_]+)"`)
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		for _, x := range use.FindAllStringSubmatch(string(read(t, f)), -1) {
			if !codes[x[1]] {
				t.Errorf("%s: no message for %s", f, x[1])
			}
		}
	}
}

func checkFloors(t *testing.T, th *Theme) {
	t.Helper()
	s := th.Slots
	bg, over, sel := s["background"], s["overlay"], s["selected"]
	ok := holds(s["text"], 4.5, bg, over, sel) && holds(s["text-dim"], 4.5, bg, over) && holds(s["muted"], 4.5, bg, over) &&
		holds(s["border"], 1.3, bg) && holds(th.Ink4, 2.2, bg)
	for _, tone := range th.Tones {
		ok = ok && holds(tone.Icon, 3, bg, over, sel) && holds(tone.Text, 4.5, bg, over) &&
			Contrast(tone.On, tone.Icon) >= 4.5 && Contrast(tone.OnStrong, tone.Strong) >= 4.5
	}
	d := th.Tones["danger"]
	if ok = ok && DeltaE(d.Icon, d.Strong) >= 0.08; !ok {
		t.Errorf("a floor is missed: %+v", th)
	}
}

// Any three colours give a theme that holds every floor, or text_unreadable.
func TestAnyThreeColours(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	c := func() string { return fmt.Sprintf("#%06x", r.Intn(1<<24)) }
	used := 0
	for range 5000 {
		f := &File{ID: "x", Name: "x", Slots: map[string]string{"background": c(), "text": c(), "primary": c(), "selected": c(), "overlay": c()}}
		if th, errs, _ := Resolve(f); errs == nil {
			used++
			checkFloors(t, th)
		}
	}
	if used < 1000 {
		t.Errorf("only %d of 5000 usable", used)
	}
}

func TestBuiltinFloors(t *testing.T) {
	for i := range Default().Themes {
		th, _, _ := Resolve(Default().Themes[i].File())
		checkFloors(t, th)
	}
}

func FuzzLoad(f *testing.F) {
	f.Add([]byte("lumi-theme: 1\nname: x\ncolors:\n  logo:\n    - \"#ffffff\"\n"))
	f.Add([]byte("name: x\nprimary: 300\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if th, errs, _ := Load(b, "x"); (th == nil) == (errs == nil) {
			t.Fatal("neither a theme nor an error, or both")
		}
	})
}

// Whatever the source, an import gives files that lumi can read, or one error.
func FuzzImport(f *testing.F) {
	f.Add([]byte("[colors.primary]\nbackground = '#000000'\nforeground = \"#ffffff\"\n"))
	f.Add([]byte("{\"name\":\"x\",\"colors\":{\"editor.background\":\"#000\",\"foreground\":\"#fff\",},}"))
	f.Add([]byte("<plist><dict><key>Background Color</key><dict><key>Red Component</key><real>1</real></dict></dict></plist>"))
	f.Add([]byte("scheme: x\nbase00: \"000000\"\n"))
	f.Add([]byte("colors:\n  primary:\n    background: '0x000000'\n    foreground: '0xffffff'\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, list, fail := Import(b, "x.yaml")
		if (len(list) == 0) == (fail == nil) {
			t.Fatal("neither themes nor an error, or both")
		}
		for _, im := range list {
			if _, errs, _ := Parse([]byte(im.Text), "x"); errs != nil {
				t.Fatalf("%v in\n%s", errs, im.Text)
			}
		}
	})
}

// craftedLegacy is 200 terminal files at the size limit, made of the shortest lines
// that still reach the colour reader.
func craftedLegacy() []Source {
	files := make([]Source, maxFiles)
	for i := range files {
		text := fmt.Sprintf("name: n%d\nlogo_colors:\n", i)
		text += strings.Repeat("- x\n", (8192-len(text))/4)
		files[i] = Source{Name: fmt.Sprintf("%03d.yaml", i), Text: text}
	}
	return files
}

// The person's folder is read at start: hostile files must not make it slow.
func BenchmarkCraftedLegacyFiles(b *testing.B) {
	files := craftedLegacy()
	b.ReportAllocs()
	for b.Loop() {
		if n := len(List(files)); n != maxFiles {
			b.Fatal(n)
		}
	}
}

// Compiling the pattern on each call costs dozens of allocations; matching costs a few.
func TestLegacyColourDoesNotCompilePerCall(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() { legacyColour("#a1b2c3") }); n > 8 {
		t.Errorf("%.0f allocations per colour", n)
	}
}
