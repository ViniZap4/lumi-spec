package themes

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// catalog.json is a copy of spec/themes/catalog.json (go:embed cannot leave the
// module); TestCatalogCopy fails when they differ.
//
//go:generate cp ../../themes/catalog.json catalog.json
//go:embed catalog.json
var catalogJSON []byte

// Text is a name in the two UI languages.
type Text struct {
	PtBR string `json:"pt-BR"`
	En   string `json:"en"`
}

// Colors is every slot plus the six palette colours.
type Colors struct {
	Slots map[string]string
	Logo  []string
}

func (c *Colors) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	c.Slots = map[string]string{}
	for k, v := range raw {
		if k == "logo" {
			if err := json.Unmarshal(v, &c.Logo); err != nil {
				return err
			}
			continue
		}
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return err
		}
		c.Slots[k] = s
	}
	return nil
}

type CatalogTheme struct {
	ID          string            `json:"id"`
	Aliases     []string          `json:"aliases"`
	Name        Text              `json:"name"`
	Description *Text             `json:"description"`
	Search      []string          `json:"search"`
	Family      string            `json:"family"`
	Group       string            `json:"group"`
	Appearance  string            `json:"appearance"`
	Pair        *string           `json:"pair"`
	Colors      Colors            `json:"colors"`
	Tones       map[string]string `json:"tones"`
	License     string            `json:"license"`
	Credit      string            `json:"credit"`
	Source      *string           `json:"source"`
}

type Catalog struct {
	Format   string   `json:"format"`
	Slots    []string `json:"slots"`
	Families []struct {
		ID   string `json:"id"`
		Name Text   `json:"name"`
	} `json:"families"`
	Defaults struct {
		Dark  string `json:"dark"`
		Light string `json:"light"`
	} `json:"defaults"`
	Themes []CatalogTheme `json:"themes"`
}

// ParseCatalog reads a catalogue file.
func ParseCatalog(data []byte) (*Catalog, error) {
	var c Catalog
	d := json.NewDecoder(bytes.NewReader(data))
	if err := d.Decode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

var builtin = sync.OnceValue(func() *Catalog {
	c, err := ParseCatalog(catalogJSON)
	if err != nil {
		panic(err)
	}
	return c
})

// Default is the embedded catalogue.
func Default() *Catalog { return builtin() }

// Builtin finds a built-in by id or alias, nil when there is none.
func Builtin(id string) *CatalogTheme {
	c := builtin()
	for i := range c.Themes {
		if c.Themes[i].ID == id {
			return &c.Themes[i]
		}
	}
	for i := range c.Themes {
		for _, a := range c.Themes[i].Aliases {
			if a == id {
				return &c.Themes[i]
			}
		}
	}
	return nil
}

func baseOf(id string) Colors {
	if t := Builtin(id); t != nil {
		return t.Colors
	}
	return Colors{}
}

// File is the built-in as a parsed theme file.
func (t *CatalogTheme) File() *File {
	f := &File{ID: t.ID, Name: t.Name.En, Appearance: t.Appearance, Slots: t.Colors.Slots, Logo: t.Colors.Logo, Strong: map[string]string{}}
	for k, v := range t.Tones {
		f.Strong[strings.TrimSuffix(k, "-strong")] = v
	}
	return f
}

// Shipped are the ids people already have in their settings: they never leave
// the catalogue, except as an alias.
var Shipped = []string{"tokyo-night", "tokyo-day", "catppuccin-mocha", "catppuccin-latte", "dracula", "lgbt-dark",
	"lgbt-light", "trans-dark", "trans-light", "transfem", "transmasc", "obsidian"}

// CheckCatalog lists what the schema cannot say (SPEC-THEMES §8, §11).
func CheckCatalog(c *Catalog) (problems []string) {
	bad := func(id, f string, a ...any) { problems = append(problems, id+": "+fmt.Sprintf(f, a...)) }
	ids, taken := map[string]*CatalogTheme{}, map[string]bool{}
	for i := range c.Themes {
		t := &c.Themes[i]
		for _, id := range append([]string{t.ID}, t.Aliases...) {
			if taken[id] {
				bad(t.ID, "id or alias %q appears twice", id)
			}
			taken[id] = true
		}
		ids[t.ID] = t
	}
	for _, id := range Shipped {
		if !taken[id] {
			bad(id, "shipped id is gone")
		}
	}
	for want, id := range map[string]string{"dark": c.Defaults.Dark, "light": c.Defaults.Light} {
		if t := ids[id]; t == nil || t.Appearance != want {
			bad("defaults", "%s default %q is not a %s theme", want, id, want)
		}
	}
	fam, last, names := map[string]int{}, 0, map[string]bool{}
	for i, f := range c.Families {
		fam[f.ID] = i + 1
	}
	for i := range c.Themes {
		t := &c.Themes[i]
		n := fam[t.Family]
		if n == 0 {
			bad(t.ID, "unknown family %q", t.Family)
		} else if n < last {
			bad(t.ID, "out of family order")
		}
		last = max(last, n)
		for _, x := range []string{"pt-BR " + t.Name.PtBR, "en " + t.Name.En} {
			if names[x] {
				bad(t.ID, "name %q appears twice", x)
			}
			names[x] = true
		}
		if badText(t.Name.PtBR, 40) || badText(t.Name.En, 40) || !visible(t.Name.PtBR) || !visible(t.Name.En) {
			bad(t.ID, "name must have 1 to 40 characters, no control characters")
		}
		if t.Pair != nil {
			if p := ids[*t.Pair]; p == nil || p.Appearance == t.Appearance {
				bad(t.ID, "pair %q is not a theme of the other appearance", *t.Pair)
			}
		}
		problems = append(problems, checkColours(t)...)
	}
	return problems
}

func checkColours(t *CatalogTheme) (problems []string) {
	bad := func(f string, a ...any) { problems = append(problems, t.ID+": "+fmt.Sprintf(f, a...)) }
	for _, k := range slotNames {
		if !reHex.MatchString(t.Colors.Slots[k]) {
			bad("slot %s is missing or not #rrggbb", k)
		}
	}
	if len(problems) > 0 {
		return problems
	}
	th, errs, warns := Resolve(t.File())
	if errs != nil {
		bad("refused: %s", errs[0].Code)
		return problems
	}
	for _, w := range warns {
		bad("%s needs a correction: %s would become %s", w.Key, w.Value, w.To)
	}
	bg := th.Slots["background"]
	if polarity := map[bool]string{true: "dark", false: "light"}[lum(th.Slots["text"]) > lum(bg)]; polarity != t.Appearance {
		bad("appearance %s, but its colours are %s", t.Appearance, polarity)
	}
	seen := map[string]bool{}
	for i, c := range t.Colors.Logo {
		if seen[c] {
			bad("logo %d repeats %s", i+1, c)
		}
		seen[c] = true
		if Contrast(c, bg) < 3 {
			bad("logo %d %s is %.2f:1 on the page, floor 3", i+1, c, Contrast(c, bg))
		}
	}
	if d := th.Tones["danger"]; DeltaE(d.Icon, d.Strong) < 0.08 {
		bad("danger-strong %s is too close to danger %s", d.Strong, d.Icon)
	}
	floorText, floorTone := 4.5, 3.0
	switch t.Family {
	case "lumi":
		floorText, floorTone = 10, 4.5
	case "access":
		floorText = 7
	}
	if r := Contrast(th.Slots["text"], bg); r < floorText {
		bad("text is %.2f:1, floor for this family %.1f", r, floorText)
	}
	for _, k := range toneOrder {
		if r := Contrast(th.Tones[k].Icon, bg); r < floorTone {
			bad("%s is %.2f:1, floor for this family %.1f", k, r, floorTone)
		}
	}
	return problems
}
