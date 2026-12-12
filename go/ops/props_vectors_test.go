package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The typed-properties family (vectors/props/cases.json,
// docs/SPEC-PROPRIEDADES.md) against props.go. TS and Swift run the same file.

type propsVectors struct {
	Today   string         `json:"today"`
	Notes   []string       `json:"notes"`
	Schema  map[string]any `json:"schema"`
	Resolve []struct {
		Name   string   `json:"name"`
		Key    string   `json:"key"`
		Value  any      `json:"value"`
		Issue  bool     `json:"issue"`
		Schema bool     `json:"schema"`
		Expect PropDesc `json:"expect"`
	} `json:"resolve"`
	NoteRef []struct {
		Name   string  `json:"name"`
		Value  string  `json:"value"`
		Expect *string `json:"expect"`
	} `json:"note_ref"`
	DateInput []struct {
		Name   string  `json:"name"`
		Input  string  `json:"input"`
		Time   bool    `json:"time"`
		Expect *string `json:"expect"`
	} `json:"date_input"`
	Route []struct {
		Name   string `json:"name"`
		Key    string `json:"key"`
		Issue  bool   `json:"issue"`
		Expect string `json:"expect"`
	} `json:"route"`
	Coerce []struct {
		Name   string `json:"name"`
		Input  string `json:"input"`
		Expect any    `json:"expect"`
	} `json:"coerce"`
}

func TestPropsVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "props", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v propsVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Resolve {
		ctx := PropCtx{Issue: c.Issue, Notes: v.Notes}
		if c.Schema {
			ctx.Schema = v.Schema
		}
		got := PropResolve(c.Key, c.Value, ctx)
		if !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("resolve %q: got %+v, want %+v", c.Name, got, c.Expect)
		}
	}
	for _, c := range v.NoteRef {
		got, ok := NoteRef(c.Value, v.Notes)
		if (c.Expect == nil) == ok || (ok && got != *c.Expect) {
			t.Errorf("note_ref %q: got %q %v, want %v", c.Name, got, ok, c.Expect)
		}
	}
	for _, c := range v.DateInput {
		got, ok := ParseDateInput(c.Input, v.Today, c.Time)
		if (c.Expect == nil) == ok || (ok && got != *c.Expect) {
			want := "null"
			if c.Expect != nil {
				want = *c.Expect
			}
			t.Errorf("date_input %q (%q): got %q %v, want %s", c.Name, c.Input, got, ok, want)
		}
	}
	if len(v.Route) == 0 || len(v.Coerce) == 0 {
		t.Fatal("route and coerce sections are required")
	}
	for _, c := range v.Route {
		if got := PropRoute(c.Key, c.Issue); got != c.Expect {
			t.Errorf("route %q: got %q, want %q", c.Name, got, c.Expect)
		}
	}
	for _, c := range v.Coerce {
		if got := PropCoerce(c.Input); !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("coerce %q (%q): got %#v, want %#v", c.Name, c.Input, got, c.Expect)
		}
	}
}

// PropRoute agrees with issue.set: every built-in issue field it routes
// to note.meta.set is one issue.set refuses as projects.model 1, and none
// it routes to issue.set is.
func TestPropRouteMatchesIssueSet(t *testing.T) {
	for key := range propIssueFields {
		raw, _ := json.Marshal(map[string]any{"issue": "X-1", "field": key, "value": nil})
		_, _, err := planIssueSet2(&MultiIn{}, raw, &Ctx{})
		model1 := err != nil && err.Code == ErrUnsupportedModel
		if via := PropRoute(key, true); (via == RouteMetaSet) != model1 {
			t.Errorf("%s: PropRoute %s, issue.set unsupported_model %v", key, via, model1)
		}
	}
}

// UserPropKey never admits a key PropResolve hides (identity, derived,
// op-owned or structural keys).
func TestUserPropKeyRefusesHidden(t *testing.T) {
	for k := range hiddenKeys {
		if UserPropKey(k) {
			t.Errorf("UserPropKey(%q) = true for a hidden key", k)
		}
	}
}
