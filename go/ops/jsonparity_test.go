package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestJSONParity(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "canvas", "json-parity.cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Numbers []struct {
			Value float64
			Text  string
		}
		Rounding []struct{ Value, Round float64 }
		Strings  []struct{ Value, Text string }
		Objects  []struct {
			Input, Stringify string
			Or               []string
		}
		Rejects []string
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Numbers) == 0 || len(doc.Rounding) == 0 || len(doc.Strings) == 0 || len(doc.Objects) == 0 || len(doc.Rejects) == 0 {
		t.Fatal("a list is empty")
	}
	for _, c := range doc.Numbers {
		if got := jsNumber(c.Value); got != c.Text {
			t.Errorf("number %v: got %s, want %s", c.Value, got, c.Text)
		}
	}
	for _, c := range doc.Rounding {
		if got := roundJS(c.Value); got != c.Round {
			t.Errorf("round %v: got %v, want %v", c.Value, got, c.Round)
		}
	}
	for _, c := range doc.Strings {
		if got := jsQuote(c.Value); got != c.Text {
			t.Errorf("string: got %s, want %s", got, c.Text)
		}
	}
	for _, c := range doc.Objects {
		v, err := parseJSON(c.Input)
		if err != nil {
			t.Fatalf("%s: %v", c.Input, err)
		}
		if got := stringify(v, ""); got != c.Stringify && !slices.Contains(c.Or, got) {
			t.Errorf("%s: got %s, want %s or %s", c.Input, got, c.Stringify, c.Or)
		}
	}
	for _, s := range doc.Rejects {
		if _, err := parseJSON(s); err == nil {
			t.Errorf("%s: not refused", s)
		}
	}
}
