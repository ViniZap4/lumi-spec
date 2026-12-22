// Command genthemes writes vectors/themes/*.cases.json and builtin.json. The cases
// are written by hand with the outcome each one must have (`want`); the reference
// (go/themes) fills in the colours, and the generator refuses to write when the
// outcome differs. messages.json is written by hand.
// Run from the repo root: go -C go run ./cmd/genthemes
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ViniZap4/lumi-spec/go/themes"
)

const dir = "../vectors/themes"

var bad int

// invisible characters are written as escapes, so the files show what they hold.
var invisible = regexp.MustCompile(`[\x{ad}\x{115f}\x{200b}-\x{200f}\x{202a}-\x{202e}\x{2060}-\x{206f}\x{2800}\x{3000}\x{3164}\x{fe00}-\x{fe0f}\x{feff}\x{ffa0}\x{e0000}-\x{e0fff}]`)

func write(name string, v any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	if bad > 0 {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, name), invisible.ReplaceAllFunc(b.Bytes(), func(r []byte) []byte {
		c, _ := utf8.DecodeRune(r)
		if hi, lo := utf16.EncodeRune(c); hi != utf8.RuneError {
			return fmt.Appendf(nil, `\u%04x\u%04x`, hi, lo)
		}
		return fmt.Appendf(nil, `\u%04x`, c)
	}), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", name)
}

// outcome is every diagnostic as "code[:line][:key]", errors first.
func outcome(errs, warns []themes.Diag) string {
	var out []string
	for i, d := range append(append([]themes.Diag{}, errs...), warns...) {
		s := d.Code
		if d.Line > 0 {
			s += fmt.Sprintf(":%d", d.Line)
		}
		if d.Key != "" {
			s += ":" + d.Key
		}
		if i < len(errs) {
			s = "!" + s
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func expect(name, got, want string) {
	if got != want {
		bad++
		fmt.Fprintf(os.Stderr, "%s:\n  got  %s\n  want %s\n", name, got, want)
	}
}

type expectation struct {
	File     *themes.File  `json:"file,omitempty"`
	Theme    *themes.Theme `json:"theme,omitempty"`
	Errors   []themes.Diag `json:"errors,omitempty"`
	Warnings []themes.Diag `json:"warnings,omitempty"`
}

type textCase struct {
	Name   string `json:"name"`
	Stem   string `json:"stem,omitempty"`
	Text   string `json:"text"`
	Pad    int    `json:"pad,omitempty"`
	want   string
	Expect expectation `json:"expect"`
}

func (c textCase) stem() string {
	if c.Stem == "" {
		return "case"
	}
	return c.Stem
}

// Padded is the text a runner feeds in: `#` up to Pad bytes.
func (c textCase) bytes() []byte {
	t := c.Text
	if n := c.Pad - len(t); n > 0 {
		t += strings.Repeat("#", n)
	}
	return []byte(t)
}

func suite(source string, cases any) map[string]any {
	return map[string]any{"source": "docs/SPEC-THEMES.md " + source, "cases": cases}
}

func main() {
	for i := range parseCases {
		c := &parseCases[i]
		c.Expect.File, c.Expect.Errors, c.Expect.Warnings = themes.Parse(c.bytes(), c.stem())
		expect(c.Name, outcome(c.Expect.Errors, c.Expect.Warnings), c.want)
	}
	for _, list := range [][]textCase{resolveCases, legacyCases} {
		for i := range list {
			c := &list[i]
			c.Expect.Theme, c.Expect.Errors, c.Expect.Warnings = themes.Load(c.bytes(), c.stem())
			expect(c.Name, outcome(c.Expect.Errors, c.Expect.Warnings), c.want)
		}
	}
	for i := range chooseCases {
		c := &chooseCases[i]
		c.Expect.Entries = themes.List(c.Files)
		c.Expect.Choice = themes.Choose(c.Expect.Entries, c.Slot, c.ID)
		got := c.Expect.Choice.From + " " + c.Expect.Choice.ID
		for _, e := range c.Expect.Entries {
			got += " " + e.File
			switch {
			case e.Errors != nil:
				got += "!"
			case e.Shadowed:
				got += "~"
			case e.Replaces != "":
				got += "="
			}
		}
		expect(c.Name, got, c.want)
	}
	for i := range importCases {
		c := &importCases[i]
		format, list, fail := themes.Import([]byte(c.Text), c.File)
		c.Expect = importExpect{Format: format, Themes: list, Error: fail}
		got := format
		if fail != nil {
			got += "!" + fail.Code
		}
		for _, im := range list {
			got += " " + im.File.ID
		}
		expect(c.Name, got, c.want)
	}
	for i := range detectCases {
		c := &detectCases[i]
		c.Expect = themes.Detect([]byte(c.Text))
		expect(c.Name, c.Expect, c.want)
	}
	have := []string{"nord", "nord-2", strings.Repeat("a", 40)}
	named := []string{"sumida", "sumida-2", "tokyo-night"} // what the settings name, on this device or not
	taken := func(id string) bool { return slices.Contains(have, id) || slices.Contains(named, id) }
	free := []map[string]string{}
	for _, id := range []string{"new", "nord", strings.Repeat("a", 40), "sumida", "sumida-3"} {
		free = append(free, map[string]string{"id": id, "expect": themes.FreeID(id, taken)})
	}

	write("parse.cases.json", suite("§3", parseCases))
	write("resolve.cases.json", suite("§4 to §6", resolveCases))
	write("legacy.cases.json", suite("§7", legacyCases))
	ch := suite("§8.1 to §8.3", chooseCases)
	ch["free_id"] = map[string]any{"taken": have, "named": named, "cases": free}
	write("choose.cases.json", ch)
	write("detect.cases.json", suite("§9.1", detectCases))
	write("import.cases.json", suite("§9", importCases))

	var list []any
	for _, t := range themes.Default().Themes {
		th, errs, warns := themes.Resolve(t.File())
		if errs != nil || warns != nil {
			expect(t.ID, outcome(errs, warns), "")
		}
		list = append(list, map[string]any{"id": t.ID, "ink-4": th.Ink4, "tones": th.Tones})
	}
	write("builtin.json", map[string]any{"source": "docs/SPEC-THEMES.md §5.3, §6 over themes/catalog.json", "themes": list})
	if bad > 0 {
		fmt.Fprintf(os.Stderr, "genthemes: %d cases differ, nothing written\n", bad)
		os.Exit(1)
	}
}
