package deviceflow

import (
	"encoding/json"
	"os"
	"testing"
)

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../vectors/device-flow/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// TestFlowVectors runs vectors/device-flow/flow.json.
func TestFlowVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			Name   string `json:"name"`
			Events []struct {
				Event
				Expect struct {
					Result   string `json:"result"`
					User     string `json:"user"`
					State    string `json:"state"`
					Interval int    `json:"interval"`
				} `json:"expect"`
			} `json:"events"`
		} `json:"cases"`
	}
	load(t, "flow.json", &doc)
	if len(doc.Cases) < 10 {
		t.Fatalf("only %d cases", len(doc.Cases))
	}
	for _, c := range doc.Cases {
		code := New()
		for i, e := range c.Events {
			a := code.Step(e.Event)
			if a.Result != e.Expect.Result || a.User != e.Expect.User || code.State != e.Expect.State || code.Interval != e.Expect.Interval {
				t.Errorf("%s, event %d (t=%d %s): got %s/%s state %s interval %d, want %s/%s state %s interval %d",
					c.Name, i, e.T, e.Op, a.Result, a.User, code.State, code.Interval,
					e.Expect.Result, e.Expect.User, e.Expect.State, e.Expect.Interval)
			}
		}
	}
}

// TestRateLimitVectors runs vectors/device-flow/ratelimit.json.
func TestRateLimitVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			Name   string `json:"name"`
			Events []struct {
				T      int    `json:"t"`
				Valid  bool   `json:"valid"`
				Expect string `json:"expect"`
			} `json:"events"`
		} `json:"cases"`
	}
	load(t, "ratelimit.json", &doc)
	for _, c := range doc.Cases {
		var l Limiter
		for i, e := range c.Events {
			if got := l.Verify(e.T, e.Valid); got != e.Expect {
				t.Errorf("%s, event %d: got %s, want %s", c.Name, i, got, e.Expect)
			}
		}
	}
}

// TestUserCodeVectors runs vectors/device-flow/usercode.json.
func TestUserCodeVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			Input  string  `json:"input"`
			Expect *string `json:"expect"`
		} `json:"cases"`
	}
	load(t, "usercode.json", &doc)
	for _, c := range doc.Cases {
		got := NormalizeUserCode(c.Input)
		want := ""
		if c.Expect != nil {
			want = *c.Expect
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", c.Input, got, want)
		}
	}
	if FormatUserCode("BCDFGHJK") != "BCDF-GHJK" {
		t.Error("format")
	}
}
