package vectors

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/ViniZap4/lumi-spec/go/reading"
)

func readingFile(t *testing.T, name string, into any) {
	t.Helper()
	b, err := os.ReadFile("../../vectors/reading/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatal(err)
	}
}

// norm round-trips v through JSON so structs and generic maps compare.
func norm(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func buildPlan(t *testing.T, tree json.RawMessage, cfg reading.Config) *reading.Plan {
	t.Helper()
	var d reading.Doc
	if err := json.Unmarshal(tree, &d); err != nil {
		t.Fatal(err)
	}
	return reading.Build(d, cfg)
}

func TestReadingPlans(t *testing.T) {
	for _, f := range []string{"tokens.cases.json", "blocks.cases.json"} {
		var doc struct {
			Cases []struct {
				Name   string          `json:"name"`
				Config reading.Config  `json:"config"`
				Tree   json.RawMessage `json:"tree"`
				Expect struct {
					Segments []json.RawMessage `json:"segments"`
					Tokens   int               `json:"tokens"`
				} `json:"expect"`
			} `json:"cases"`
		}
		readingFile(t, f, &doc)
		for _, c := range doc.Cases {
			p := buildPlan(t, c.Tree, c.Config)
			var want []any
			for _, s := range c.Expect.Segments {
				var v any
				_ = json.Unmarshal(s, &v)
				want = append(want, v)
			}
			got := norm(p.Segs)
			if g, _ := got.([]any); !reflect.DeepEqual(g, want) && !(len(g) == 0 && len(want) == 0) {
				t.Errorf("%s/%s: segments differ", f, c.Name)
			}
			if p.Tokens != c.Expect.Tokens {
				t.Errorf("%s/%s: tokens %d want %d", f, c.Name, p.Tokens, c.Expect.Tokens)
			}
		}
	}
}

func TestReadingORPAndDelay(t *testing.T) {
	var orp struct {
		Cases []struct {
			Name, Text string
			Expect     int
		} `json:"cases"`
	}
	readingFile(t, "orp.cases.json", &orp)
	for _, c := range orp.Cases {
		if got := reading.ORP(c.Text); got != c.Expect {
			t.Errorf("orp/%s: %d want %d", c.Name, got, c.Expect)
		}
	}
	var dl struct {
		Cases []struct {
			Name      string         `json:"name"`
			Text      string         `json:"text"`
			Kind      string         `json:"kind"`
			Pause     string         `json:"pause"`
			Config    reading.Config `json:"config"`
			RampIndex int            `json:"ramp_index"`
			Expect    int            `json:"expect"`
		} `json:"cases"`
		Holds []struct {
			Name       string  `json:"name"`
			MS         int     `json:"ms"`
			PauseScale float64 `json:"pause_scale"`
			Expect     int     `json:"expect"`
		} `json:"holds"`
	}
	readingFile(t, "delay.cases.json", &dl)
	for _, c := range dl.Cases {
		got := reading.TokenDelay(c.Text, c.Kind, c.Pause, reading.EffectiveWPM(c.Config, c.RampIndex), c.Config.PauseScale)
		if got != c.Expect {
			t.Errorf("delay/%s: %d want %d", c.Name, got, c.Expect)
		}
	}
	for _, h := range dl.Holds {
		if got := reading.HoldMS(h.MS, h.PauseScale); got != h.Expect {
			t.Errorf("hold/%s: %d want %d", h.Name, got, h.Expect)
		}
	}
}

func TestReadingETAAndResume(t *testing.T) {
	var eta struct {
		Cases []struct {
			Name      string          `json:"name"`
			Config    reading.Config  `json:"config"`
			Tree      json.RawMessage `json:"tree"`
			From      int             `json:"from"`
			RampIndex int             `json:"ramp_index"`
			Expect    struct {
				Steps []reading.Step `json:"steps"`
				MS    int            `json:"ms"`
				Shown int            `json:"shown_s"`
				Read  int            `json:"read"`
				Total int            `json:"total"`
			} `json:"expect"`
		} `json:"cases"`
	}
	readingFile(t, "eta.cases.json", &eta)
	for _, c := range eta.Cases {
		p := buildPlan(t, c.Tree, c.Config)
		st := reading.Timeline(p, c.Config, c.From, c.RampIndex)
		if c.Expect.Steps != nil && !reflect.DeepEqual(st, c.Expect.Steps) {
			t.Errorf("eta/%s: steps differ", c.Name)
		}
		ms, shown := reading.TimeLeft(p, c.Config, c.From, c.RampIndex)
		r, tot := reading.Progress(p, c.From)
		if ms != c.Expect.MS || shown != c.Expect.Shown || r != c.Expect.Read || tot != c.Expect.Total {
			t.Errorf("eta/%s: %d %d %d %d", c.Name, ms, shown, r, tot)
		}
	}
	var rs struct {
		Cases []struct {
			Name   string                  `json:"name"`
			Tree   json.RawMessage         `json:"tree"`
			Anchor reading.Anchor          `json:"anchor"`
			Expect struct{ Step, Seg int } `json:"expect"`
		} `json:"cases"`
	}
	readingFile(t, "resume.cases.json", &rs)
	for _, c := range rs.Cases {
		p := buildPlan(t, c.Tree, reading.DefaultConfig())
		step, seg := reading.Resolve(p, c.Anchor)
		if step != c.Expect.Step || seg != c.Expect.Seg {
			t.Errorf("resume/%s: %d/%d want %d/%d", c.Name, step, seg, c.Expect.Step, c.Expect.Seg)
		}
	}
}
