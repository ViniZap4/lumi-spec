package themes

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/ViniZap4/lumi-spec/go/vectors"
)

const tdir = "../../themes/"

func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCatalogCopy(t *testing.T) {
	if !bytes.Equal(read(t, tdir+"catalog.json"), catalogJSON) {
		t.Fatal("go/themes/catalog.json differs from themes/catalog.json: run go generate ./themes")
	}
}

func TestCatalogSchema(t *testing.T) {
	s, err := vectors.LoadSchema(tdir + "catalog.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	problems, err := s.ValidateJSON(read(t, tdir+"catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

func TestCatalogRules(t *testing.T) {
	for _, p := range CheckCatalog(Default()) {
		t.Error(p)
	}
	t.Logf("%d themes", len(Default().Themes))
}

// Every source, credit and licence of the catalogue is in the credits file.
func TestCredits(t *testing.T) {
	md := string(read(t, tdir+"CREDITS.md"))
	for _, th := range Default().Themes {
		for _, x := range []string{th.Name.En, th.Credit} {
			if !strings.Contains(md, x) {
				t.Errorf("CREDITS.md lacks %q (%s)", x, th.ID)
			}
		}
		if th.Source != nil && !strings.Contains(md, *th.Source) {
			t.Errorf("CREDITS.md lacks %s (%s)", *th.Source, th.ID)
		}
	}
}

func TestCatalogRulesCatchMistakes(t *testing.T) {
	for want, breakIt := range map[string]func(c *Catalog){
		"shipped id is gone":        func(c *Catalog) { c.Themes[12].ID = "ultra" },
		"is not a dark theme":       func(c *Catalog) { c.Defaults.Dark = "lumi-dia" },
		"needs a correction":        func(c *Catalog) { c.Themes[1].Colors.Slots["accent"] = "#ffee88" },
		"on the page, floor 3":      func(c *Catalog) { c.Themes[1].Colors.Logo[0] = "#ffee88" },
		"of the other appearance":   func(c *Catalog) { p := "obsidian"; c.Themes[0].Pair = &p },
		"but its colours are":       func(c *Catalog) { c.Themes[0].Appearance = "light" },
		"id or alias \"dracula\"":   func(c *Catalog) { c.Themes[0].Aliases = []string{"dracula"} },
		"is missing or not #rrggbb": func(c *Catalog) { delete(c.Themes[3].Colors.Slots, "success") },
		"is too close to danger": func(c *Catalog) {
			c.Themes[0].Tones = map[string]string{"danger-strong": c.Themes[0].Colors.Slots["error"]}
		},
		"out of family order": func(c *Catalog) { c.Themes[0].Family = "classic" },
	} {
		c, err := ParseCatalog(catalogJSON)
		if err != nil {
			t.Fatal(err)
		}
		breakIt(c)
		if !strings.Contains(strings.Join(CheckCatalog(c), "\n"), want) {
			t.Errorf("not caught: %s", want)
		}
	}
}
