package projnav

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The projnav family (vectors/projnav, docs/SPEC-NAVEGACAO-PROJETOS.md)
// against this package. The web, Apple and TUI ports run the same files.

const vdir = "../../vectors/projnav"

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(vdir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// same compares through the JSON form, so omitempty and number types
// normalise.
func same(t *testing.T, name string, got, want any) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	var gv, wv any
	_ = json.Unmarshal(g, &gv)
	_ = json.Unmarshal(w, &wv)
	if !reflect.DeepEqual(gv, wv) {
		t.Errorf("%s:\n got  %s\n want %s", name, g, w)
	}
}

func TestViews(t *testing.T) {
	var f struct {
		Registry []struct {
			Digit int    `json:"digit"`
			ID    View   `json:"id"`
			Label string `json:"label"`
		} `json:"registry"`
		Default []struct {
			Overview bool `json:"overview"`
			Expect   View `json:"expect"`
		} `json:"default"`
		Step []struct {
			From   View `json:"from"`
			By     int  `json:"by"`
			Expect View `json:"expect"`
		} `json:"step"`
		Parse []struct {
			View    string `json:"view"`
			Display string `json:"display"`
			Expect  *View  `json:"expect"`
		} `json:"parse"`
		Cursor []struct {
			Name      string   `json:"name"`
			View      View     `json:"view"`
			Shared    string   `json:"shared"`
			Visible   []string `json:"visible"`
			Ancestors []string `json:"ancestors"`
			Expect    string   `json:"expect"`
		} `json:"cursor"`
	}
	load(t, "views.json", &f)
	if len(f.Registry) != len(Views) {
		t.Fatalf("registry has %d views, want %d", len(f.Registry), len(Views))
	}
	for _, r := range f.Registry {
		if v, ok := ByDigit(r.Digit); !ok || v != r.ID || Labels[v] != r.Label || Digit(v) != r.Digit {
			t.Errorf("registry %d: got %q %q", r.Digit, v, Labels[v])
		}
	}
	for _, c := range f.Default {
		same(t, "default", Default(c.Overview), c.Expect)
	}
	for _, c := range f.Step {
		same(t, "step "+string(c.From), StepView(c.From, c.By), c.Expect)
	}
	for _, c := range f.Parse {
		v, ok := Parse(c.View, c.Display)
		if (c.Expect == nil) == ok || (ok && v != *c.Expect) {
			t.Errorf("parse %q/%q: got %q %v, want %v", c.View, c.Display, v, ok, c.Expect)
		}
	}
	for _, c := range f.Cursor {
		same(t, "cursor "+c.Name, CursorIn(c.View, c.Shared, c.Visible, c.Ancestors), c.Expect)
	}
	t.Logf("%d step, %d parse, %d cursor cases", len(f.Step), len(f.Parse), len(f.Cursor))
}

func TestHistory(t *testing.T) {
	var f struct {
		Cases []struct {
			Name   string  `json:"name"`
			Ops    []Op    `json:"ops"`
			Expect History `json:"expect"`
		} `json:"cases"`
	}
	load(t, "history.json", &f)
	for _, c := range f.Cases {
		h := NewHistory()
		for _, op := range c.Ops {
			h.Apply(op)
		}
		same(t, c.Name, h, c.Expect)
	}
	t.Logf("%d history cases", len(f.Cases))
}

type rulerFile struct {
	Cycles []Cycle `json:"cycles"`
	Labels []struct {
		Px     *float64 `json:"px"`
		Cols   *int     `json:"cols"`
		Expect int      `json:"expect"`
	} `json:"labels"`
	Window []struct {
		Name   string `json:"name"`
		N      int    `json:"n"`
		Viewed int    `json:"viewed"`
		Labels int    `json:"labels"`
		Expect *struct {
			First  int `json:"first"`
			Last   int `json:"last"`
			Centre int `json:"centre"`
		} `json:"expect"`
	} `json:"window"`
	Positions []struct {
		Name   string    `json:"name"`
		N      int       `json:"n"`
		Labels int       `json:"labels"`
		Centre float64   `json:"centre"`
		At     []int     `json:"at"`
		Expect []float64 `json:"expect"`
	} `json:"positions"`
	Ticks []struct {
		Name   string  `json:"name"`
		Cycles []Cycle `json:"cycles"`
		Expect struct {
			Order   []string `json:"order"`
			Ticks   []Tick   `json:"ticks"`
			Default *string  `json:"default"`
			Active  *string  `json:"active"`
		} `json:"expect"`
	} `json:"ticks"`
	Group []struct {
		Name     string  `json:"name"`
		N        int     `json:"n"`
		Labels   int     `json:"labels"`
		Track    float64 `json:"track"`
		MinPitch float64 `json:"min_pitch"`
		Expect   int     `json:"expect"`
	} `json:"group"`
	Buckets []struct {
		Name   string   `json:"name"`
		Viewed string   `json:"viewed"`
		Labels int      `json:"labels"`
		M      int      `json:"m"`
		Expect []Bucket `json:"expect"`
	} `json:"buckets"`
	Step []struct {
		Name   string `json:"name"`
		N      int    `json:"n"`
		Viewed int    `json:"viewed"`
		By     int    `json:"by"`
		Expect struct {
			To   int    `json:"to"`
			Edge string `json:"edge"`
		} `json:"expect"`
	} `json:"step"`
	Glyph []struct {
		Height float64 `json:"height"`
		Expect string  `json:"expect"`
	} `json:"glyph"`
	Truncate []struct {
		Label  string `json:"label"`
		Width  int    `json:"width"`
		Expect string `json:"expect"`
	} `json:"truncate"`
}

func names(cs []Cycle) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Name()
	}
	return out
}

func nameAt(cs []Cycle, i int) *string {
	if i < 0 {
		return nil
	}
	n := cs[i].Name()
	return &n
}

func TestRuler(t *testing.T) {
	var f rulerFile
	load(t, "ruler.json", &f)
	for _, c := range f.Labels {
		switch {
		case c.Px != nil:
			same(t, "labels px", LabelsForWidth(*c.Px), c.Expect)
		case c.Cols != nil:
			same(t, "labels cols", LabelsForCols(*c.Cols), c.Expect)
		}
	}
	for _, c := range f.Window {
		first, last, centre, ok := Window(c.N, c.Viewed, c.Labels)
		if (c.Expect == nil) == ok {
			t.Errorf("window %s: ok=%v", c.Name, ok)
			continue
		}
		if ok && (first != c.Expect.First || last != c.Expect.Last || centre != c.Expect.Centre) {
			t.Errorf("window %s: got %d..%d c%d, want %+v", c.Name, first, last, centre, *c.Expect)
		}
	}
	for _, c := range f.Positions {
		xs := Positions(c.N, c.Labels, c.Centre)
		for i, k := range c.At {
			if math.Abs(xs[k]-c.Expect[i]) > 0.01 {
				t.Errorf("positions %s: x[%d] = %.4f, want %.2f", c.Name, k, xs[k], c.Expect[i])
			}
		}
		if total := xs[len(xs)-1]; total >= 100 || xs[0] <= 0 {
			t.Errorf("positions %s: outside the track", c.Name)
		}
	}
	for _, c := range f.Ticks {
		cs := c.Cycles
		if cs == nil {
			cs = f.Cycles
		}
		ord := Order(cs)
		ticks := Ticks(ord)
		same(t, "ticks "+c.Name+" order", names(ord), c.Expect.Order)
		if c.Expect.Ticks != nil {
			same(t, "ticks "+c.Name, ticks, c.Expect.Ticks)
		}
		same(t, "ticks "+c.Name+" default", nameAt(ord, DefaultIndex(ord)), c.Expect.Default)
		same(t, "ticks "+c.Name+" active", nameAt(ord, ActiveIndex(ord)), c.Expect.Active)
	}
	for _, c := range f.Group {
		same(t, "group "+c.Name, GroupSize(c.N, c.Labels, c.Track, c.MinPitch), c.Expect)
	}
	ord := Order(f.Cycles)
	ticks := Ticks(ord)
	for _, c := range f.Buckets {
		v, _ := ResolveName(ord, c.Viewed)
		first, last, _, _ := Window(len(ord), v, c.Labels)
		same(t, "buckets "+c.Name, Buckets(ticks, first, last, c.M), c.Expect)
	}
	for _, c := range f.Step {
		to, edge := StepCycle(c.N, c.Viewed, c.By)
		if to != c.Expect.To || edge != c.Expect.Edge {
			t.Errorf("step %s: got %d %q, want %+v", c.Name, to, edge, c.Expect)
		}
	}
	for _, c := range f.Glyph {
		same(t, "glyph", Glyph(c.Height), c.Expect)
	}
	for _, c := range f.Truncate {
		same(t, "truncate "+c.Label, Truncate(c.Label, c.Width), c.Expect)
	}
	t.Logf("%d window, %d positions, %d ticks, %d group, %d buckets, %d step cases",
		len(f.Window), len(f.Positions), len(f.Ticks), len(f.Group), len(f.Buckets), len(f.Step))
}

func TestJump(t *testing.T) {
	var f struct {
		Cycles  []Cycle `json:"cycles"`
		Cmdline []struct {
			Line   string   `json:"line"`
			Expect *Command `json:"expect"`
		} `json:"cmdline"`
		Keys []struct {
			Keys   []string   `json:"keys"`
			Expect GotoResult `json:"expect"`
		} `json:"keys"`
		Numbers []struct {
			Name   string `json:"name"`
			Expect *int   `json:"expect"`
		} `json:"numbers"`
		Number []struct {
			Name   string  `json:"name"`
			Cycles []Cycle `json:"cycles"`
			N      int     `json:"n"`
			Expect struct {
				Cycle  *string            `json:"cycle"`
				Error  *NotFound          `json:"error"`
				Notice *map[string]string `json:"notice"`
			} `json:"expect"`
		} `json:"number"`
		Name []struct {
			Query  string  `json:"query"`
			Expect *string `json:"expect"`
		} `json:"name"`
	}
	load(t, "jump.json", &f)
	for _, c := range f.Cmdline {
		got, ok := ParseCommand(c.Line)
		if !ok {
			same(t, "cmdline "+c.Line, nil, c.Expect)
			continue
		}
		same(t, "cmdline "+c.Line, got, c.Expect)
	}
	for _, c := range f.Keys {
		same(t, "keys", GotoKeys(c.Keys), c.Expect)
	}
	for _, c := range f.Numbers {
		n, ok := Number(c.Name)
		if (c.Expect == nil) == ok || (ok && n != *c.Expect) {
			t.Errorf("number of %q: got %d %v, want %v", c.Name, n, ok, c.Expect)
		}
	}
	for _, c := range f.Number {
		cs := c.Cycles
		if cs == nil {
			cs = f.Cycles
		}
		i, nf := ResolveNumber(cs, c.N)
		same(t, "number "+c.Name, nameAt(cs, i), c.Expect.Cycle)
		same(t, "number "+c.Name+" error", nf, c.Expect.Error)
		if nf != nil {
			same(t, "number "+c.Name+" notice", map[string]string{"pt-BR": Notice("pt-BR", c.N, nf), "en": Notice("en", c.N, nf)}, c.Expect.Notice)
		}
	}
	for _, c := range f.Name {
		i, _ := ResolveName(f.Cycles, c.Query)
		same(t, "name "+c.Query, nameAt(f.Cycles, i), c.Expect)
	}
	t.Logf("%d cmdline, %d keys, %d numbers, %d number, %d name cases", len(f.Cmdline), len(f.Keys), len(f.Numbers), len(f.Number), len(f.Name))
}

func TestPicker(t *testing.T) {
	var f struct {
		Cycles []Cycle `json:"cycles"`
		Match  []struct {
			Cycle  string `json:"cycle"`
			Query  string `json:"query"`
			Expect bool   `json:"expect"`
		} `json:"match"`
		Rows []struct {
			Name   string `json:"name"`
			Query  string `json:"query"`
			Viewed string `json:"viewed"`
			Expect []Row  `json:"expect"`
			Cursor string `json:"cursor"`
		} `json:"rows"`
	}
	load(t, "picker.json", &f)
	ord := Order(f.Cycles)
	byName := map[string]Cycle{}
	for _, c := range ord {
		byName[c.Name()] = c
	}
	for _, c := range f.Match {
		same(t, "match "+c.Cycle+" "+c.Query, Matches(byName[c.Cycle], c.Query), c.Expect)
	}
	for _, c := range f.Rows {
		rows := PickerRows(ord, c.Query, c.Viewed)
		same(t, "rows "+c.Name, rows, c.Expect)
		same(t, "rows "+c.Name+" cursor", PickerCursor(rows, c.Query, c.Viewed), c.Cursor)
	}
	t.Logf("%d match, %d rows cases", len(f.Match), len(f.Rows))
}
