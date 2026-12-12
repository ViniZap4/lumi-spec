package notaline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The notaline family (vectors/notaline) against this package. The web,
// Apple and TUI ports run the same files.

const vdir = "../../vectors/notaline"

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

// same compares through the JSON form, so number types normalise.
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

func TestPropLine(t *testing.T) {
	var f struct {
		Compose []struct {
			Name   string          `json:"name"`
			Input  Input           `json:"input"`
			Expect json.RawMessage `json:"expect"`
		} `json:"compose"`
		Fit []struct {
			Name  string `json:"name"`
			Input struct {
				Items  []FitItem `json:"items"`
				Sep    int       `json:"sep"`
				More   int       `json:"more"`
				Budget int       `json:"budget"`
			} `json:"input"`
			Expect struct {
				Kept    []int `json:"kept"`
				More    int   `json:"more"`
				Clipped bool  `json:"clipped"`
			} `json:"expect"`
		} `json:"fit"`
	}
	load(t, "propline.json", &f)
	if len(f.Compose) == 0 || len(f.Fit) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Compose {
		var want any
		_ = json.Unmarshal(c.Expect, &want)
		same(t, "compose/"+c.Name, Compose(c.Input), want)
	}
	for _, c := range f.Fit {
		kept, more, clipped := Fit(c.Input.Items, c.Input.Sep, c.Input.Budget, c.Input.More)
		same(t, "fit/"+c.Name, map[string]any{"kept": kept, "more": more, "clipped": clipped}, c.Expect)
	}
}

// Compose's drop ranks feed Fit directly: a composed line always fits a
// wide budget untouched.
func TestComposeFeedsFit(t *testing.T) {
	l := Compose(Input{Today: "2026-12-11", Props: []Prop{{"status", "status", "revisao"}, {"assignee", "person", "ana"}}, Tasks: Tasks{Total: 2, Done: 1}})
	var items []FitItem
	for _, it := range l.Items {
		fi := FitItem{W: 5, Prop: it["prop"].(bool)}
		if d, ok := it["drop"].(*int); ok {
			fi.Drop = d
		}
		items = append(items, fi)
	}
	kept, more, clipped := Fit(items, 3, 80, l.More)
	if len(kept) != len(items) || more != 0 || clipped {
		t.Fatalf("kept %v more %d clipped %v", kept, more, clipped)
	}
	kept, more, _ = Fit(items, 3, 5, l.More)
	if len(kept) != 1 || more != 1 {
		t.Fatalf("narrow: kept %v more %d", kept, more)
	}
}

func TestConvLine(t *testing.T) {
	var f struct {
		Cases []struct {
			Name   string          `json:"name"`
			Input  ConvInput       `json:"input"`
			Expect json.RawMessage `json:"expect"`
		} `json:"cases"`
	}
	load(t, "convline.json", &f)
	if len(f.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		var want any
		_ = json.Unmarshal(c.Expect, &want)
		same(t, c.Name, Summarise(c.Input), want)
	}
}
