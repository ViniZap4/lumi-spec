package panelread

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// The panelread family (vectors/panelread) against this package. The web
// and Apple ports run the same file.
func TestVectors(t *testing.T) {
	b, err := os.ReadFile("../../vectors/panelread/panelread.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			Name  string `json:"name"`
			Input struct {
				Body  string `json:"body"`
				Title string `json:"title"`
			} `json:"input"`
			Expect struct {
				Hidden  *Range `json:"hidden"`
				Landing int    `json:"landing"`
			} `json:"expect"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Cases) < 20 {
		t.Fatalf("only %d cases", len(doc.Cases))
	}
	for _, c := range doc.Cases {
		if got := Title(c.Input.Body, c.Input.Title); !reflect.DeepEqual(got, c.Expect.Hidden) {
			t.Errorf("%s: Title = %v, want %v", c.Name, got, c.Expect.Hidden)
		}
		if got := Landing(c.Input.Body, c.Input.Title); got != c.Expect.Landing {
			t.Errorf("%s: Landing = %d, want %d", c.Name, got, c.Expect.Landing)
		}
	}
}

func TestFold(t *testing.T) {
	if Fold("  ÁRVORE \t de ") != "árvore de" {
		t.Error(Fold("  ÁRVORE \t de "))
	}
	if HeadingText("Aprender C#") != "Aprender C#" || HeadingText("Aprender C# ##") != "Aprender C#" {
		t.Error("closing run")
	}
}
